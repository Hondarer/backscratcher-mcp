package tools

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"modernc.org/sqlite"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

const (
	// maxSQLiteRows is the most rows sqlite_query returns.
	maxSQLiteRows = 10000
	// sqliteBlobPreview is how many bytes of a BLOB are shown.
	sqliteBlobPreview = 16
)

// sqliteQueryTimeout bounds one call (a variable so that tests can shorten it).
var sqliteQueryTimeout = 30 * time.Second

// registerSQLiteQuery defines sqlite_query.
func registerSQLiteQuery(r *Registry, d *Deps) {
	add(r, groupFiles, &mcp.Tool{
		Name:  "sqlite_query",
		Title: "Query SQLite",
		Description: "Run one read statement (SELECT, WITH, VALUES, EXPLAIN or a read-only PRAGMA) on a SQLite database file, opened read-only; ? placeholders take params. " +
			"Returns columns, rows (arrays of values; a BLOB is shown as its size and first bytes in hex), count and truncated (more than max_rows rows). " +
			"Without sql it returns the schema (tables: name, type, tbl_name, sql; with row_counts also row_count). " +
			"Writes, several statements, ATTACH and extensions are refused. A WAL database whose -shm file cannot be created is read as immutable (result immutable: true; changes still in the WAL are not seen). A call stops after 30 seconds.",
		Annotations: readOnly(),
	}, d.sqliteQuery)
}

// SQLiteQueryInput is the input of sqlite_query.
type SQLiteQueryInput struct {
	Path      string `json:"path" jsonschema:"SQLite database file"`
	SQL       string `json:"sql,omitempty" jsonschema:"one read statement; omit to get the schema"`
	Params    []any  `json:"params,omitempty" jsonschema:"values for the ? placeholders (strings, numbers, booleans, null)"`
	MaxRows   int    `json:"max_rows,omitempty" jsonschema:"most rows to return (default 100, max 10000; larger values are an error)"`
	RowCounts bool   `json:"row_counts,omitempty" jsonschema:"schema only: count the rows of each table (default false; slow on large tables)"`
}

// PathArgs passes the database to the policy check as a read target.
func (in SQLiteQueryInput) PathArgs() (read, write []string) { return []string{in.Path}, nil }

// SQLiteTable is one schema object.
type SQLiteTable struct {
	Name     string `json:"name"`
	Type     string `json:"type" jsonschema:"table, view, index or trigger"`
	TblName  string `json:"tbl_name"`
	SQL      string `json:"sql,omitempty"`
	RowCount *int64 `json:"row_count,omitempty" jsonschema:"rows of a table (row_counts true)"`
}

// SQLiteQueryOutput is the output of sqlite_query.
type SQLiteQueryOutput struct {
	Immutable       bool          `json:"immutable,omitempty" jsonschema:"the database was opened immutable because its WAL index could not be created; changes still in the WAL are not included"`
	Tables          []SQLiteTable `json:"tables,omitempty" jsonschema:"schema (when sql is omitted)"`
	Columns         []string      `json:"columns"`
	Rows            [][]any       `json:"rows" jsonschema:"each row is an array of values in the order of columns"`
	Count           int           `json:"count" jsonschema:"rows (or schema objects) returned"`
	PageLimitReason string        `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool          `json:"truncated,omitempty" jsonschema:"more rows existed than max_rows or the output limit allowed"`
}

// AuditSummary reports the amount returned.
func (o SQLiteQueryOutput) AuditSummary() map[string]any {
	return map[string]any{"count": o.Count}
}

// sqliteReadPragmas are the PRAGMAs that only read, with or without an argument (the table named).
var sqliteReadPragmas = map[string]bool{
	"table_info": true, "table_xinfo": true, "table_list": true, "index_list": true, "index_info": true,
	"index_xinfo": true, "foreign_key_list": true,
}

// sqliteGetterPragmas are the PRAGMAs allowed only without an argument (reading a setting).
var sqliteGetterPragmas = map[string]bool{
	"database_list": true, "collation_list": true, "function_list": true, "module_list": true, "pragma_list": true,
	"compile_options": true, "user_version": true, "schema_version": true, "application_id": true,
	"page_count": true, "page_size": true, "encoding": true, "freelist_count": true, "journal_mode": true,
	"foreign_keys": true, "data_version": true, "max_page_count": true, "auto_vacuum": true, "query_only": true,
}

// sqliteAuthorize allows only reading: SELECT, reads of columns, functions except load_extension,
// recursion, and the read-only PRAGMAs. Everything else (writes, ATTACH, DETACH, transactions, DDL)
// is denied.
func sqliteAuthorize(action sqlite.AuthorizerActionCode, arg1, arg2, _, _ string) sqlite.AuthorizerReturnCode {
	switch action {
	case sqlite.AuthSelect, sqlite.AuthRead, sqlite.AuthRecursive:
		return sqlite.AuthorizerOK
	case sqlite.AuthFunction:
		if strings.EqualFold(arg2, "load_extension") {
			return sqlite.AuthorizerDeny
		}
		return sqlite.AuthorizerOK
	case sqlite.AuthPragma:
		name := strings.ToLower(arg1)
		if sqliteReadPragmas[name] || (sqliteGetterPragmas[name] && arg2 == "") {
			return sqlite.AuthorizerOK
		}
	}
	return sqlite.AuthorizerDeny
}

// checkSQLiteStatement requires exactly one statement that starts with a read keyword. The
// authorizer is the real guard; this gives a clear message and refuses a second statement, which
// the driver would otherwise run after the first.
func checkSQLiteStatement(q string) error {
	end := -1 // index of the first ';' outside quotes and comments
	first := ""
	i := 0
	for i < len(q) {
		c := q[i]
		switch {
		case c == '-' && i+1 < len(q) && q[i+1] == '-':
			for i < len(q) && q[i] != '\n' {
				i++
			}
			continue
		case c == '/' && i+1 < len(q) && q[i+1] == '*':
			j := strings.Index(q[i+2:], "*/")
			if j < 0 {
				i = len(q)
			} else {
				i += j + 4
			}
			continue
		case c == '\'' || c == '"' || c == '`' || c == '[':
			closer := c
			if c == '[' {
				closer = ']'
			}
			i++
			for i < len(q) {
				if q[i] == closer {
					if closer != ']' && i+1 < len(q) && q[i+1] == closer { // doubled quote
						i += 2
						continue
					}
					break
				}
				i++
			}
			if first == "" {
				first = "?"
			}
			i++
			continue
		case c == ';':
			if end < 0 {
				end = i
			}
			i++
			continue
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '(':
			i++
			continue
		}
		if end >= 0 {
			return failure.Errorf(failure.Invalid, "only one statement is allowed")
		}
		if first == "" {
			j := i
			for j < len(q) && (q[j] >= 'a' && q[j] <= 'z' || q[j] >= 'A' && q[j] <= 'Z') {
				j++
			}
			first = strings.ToLower(q[i:max(j, i+1)])
		}
		i++
	}
	switch first {
	case "select", "with", "values", "explain", "pragma":
		return nil
	case "":
		return failure.Errorf(failure.Invalid, "sql is empty")
	case "attach":
		return failure.Errorf(failure.Denied, "ATTACH is not allowed")
	}
	return failure.Errorf(failure.Invalid, "only SELECT, WITH, VALUES, EXPLAIN and read-only PRAGMA statements are allowed, not %q", first)
}

func sqliteDSN(path string, immutable bool) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	p := filepath.ToSlash(abs)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p // a Windows drive path
	}
	u := url.URL{Scheme: "file", Path: p}
	q := "mode=ro"
	if immutable {
		q += "&immutable=1"
	}
	return u.String() + "?" + q
}

// sqliteParam turns one JSON value into a bind value.
func sqliteParam(v any) (any, error) {
	switch x := v.(type) {
	case nil, string, bool, int64:
		return x, nil
	case int:
		return int64(x), nil
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1<<53 {
			return int64(x), nil
		}
		return x, nil
	}
	return nil, failure.Errorf(failure.Invalid, "params must be strings, numbers, booleans or null, not %T", v)
}

// sqliteValue converts a column value for JSON output.
func sqliteValue(v any) any {
	switch x := v.(type) {
	case []byte:
		n := min(len(x), sqliteBlobPreview)
		s := fmt.Sprintf("blob(%d bytes) 0x%s", len(x), hex.EncodeToString(x[:n]))
		if len(x) > n {
			s += "..."
		}
		return s
	case time.Time:
		return x.Format(time.RFC3339Nano)
	case float64:
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return fmt.Sprint(x)
		}
	}
	return v
}

func (d *Deps) sqliteQuery(ctx context.Context, _ *mcp.CallToolRequest, in SQLiteQueryInput) (*mcp.CallToolResult, SQLiteQueryOutput, error) {
	var out SQLiteQueryOutput
	if in.Path == "" {
		return nil, out, failure.Errorf(failure.Invalid, "path is required")
	}
	rowCap, err := boundedArg("max_rows", in.MaxRows, 100, maxSQLiteRows, "")
	if err != nil {
		return nil, out, err
	}
	args := make([]any, len(in.Params))
	for i, p := range in.Params {
		v, err := sqliteParam(p)
		if err != nil {
			return nil, out, err
		}
		args[i] = v
	}
	schema := strings.TrimSpace(in.SQL) == ""
	if schema {
		if len(args) > 0 {
			return nil, out, failure.Errorf(failure.Invalid, "params need sql")
		}
	} else if err := checkSQLiteStatement(in.SQL); err != nil {
		return nil, out, err
	}
	info, err := os.Stat(in.Path)
	if err != nil {
		return nil, out, err
	}
	if err := requireRegular(in.Path, "sqlite_query", info.Mode()); err != nil {
		return nil, out, err
	}

	ctx, cancel := context.WithTimeout(ctx, sqliteQueryTimeout)
	defer cancel()
	run := func(immutable bool) (SQLiteQueryOutput, error) {
		o := SQLiteQueryOutput{Immutable: immutable, Columns: []string{}, Rows: [][]any{}}
		if schema {
			return o, d.sqliteSchema(ctx, in, immutable, rowCap, &o)
		}
		return o, d.sqliteRows(ctx, in, immutable, args, rowCap, &o)
	}
	out, err = run(false)
	if err != nil && ctx.Err() == nil && sqliteWALNoShm(in.Path, err) {
		if out2, err2 := run(true); err2 == nil {
			return nil, out2, nil
		}
	}
	if err != nil {
		if ctx.Err() != nil {
			return nil, SQLiteQueryOutput{}, fmt.Errorf("query stopped: %w", ctx.Err())
		}
		return nil, SQLiteQueryOutput{}, err
	}
	return nil, out, nil
}

// sqliteWALNoShm reports whether err is the failure of a read-only open of a WAL database whose
// -shm file cannot be created.
func sqliteWALNoShm(path string, err error) bool {
	msg := strings.ToLower(err.Error())
	if !strings.Contains(msg, "unable to open") && !strings.Contains(msg, "readonly") && !strings.Contains(msg, "read-only") && !strings.Contains(msg, "cantopen") {
		return false
	}
	f, openErr := os.Open(path)
	if openErr != nil {
		return false
	}
	defer f.Close()
	h := make([]byte, 20)
	if _, err := io.ReadFull(f, h); err != nil {
		return false
	}
	return string(h[:15]) == "SQLite format 3" && h[18] == 2 && h[19] == 2
}

// sqliteConn opens the database read-only on one connection with the authorizer installed.
func sqliteConn(ctx context.Context, path string, immutable bool) (*sql.Conn, func(), error) {
	db, err := sql.Open("sqlite", sqliteDSN(path, immutable))
	if err != nil {
		return nil, nil, err
	}
	db.SetMaxOpenConns(1)
	conn, err := db.Conn(ctx)
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	closeAll := func() { conn.Close(); db.Close() }
	if _, err := conn.ExecContext(ctx, "PRAGMA query_only = 1"); err != nil {
		closeAll()
		return nil, nil, err
	}
	err = conn.Raw(func(dc any) error {
		reg, ok := dc.(sqlite.AuthorizerRegisterer)
		if !ok {
			return errors.New("the SQLite driver does not support an authorizer")
		}
		return reg.RegisterAuthorizer(sqliteAuthorize)
	})
	if err != nil {
		closeAll()
		return nil, nil, err
	}
	return conn, closeAll, nil
}

// sqliteRows runs the user's statement.
func (d *Deps) sqliteRows(ctx context.Context, in SQLiteQueryInput, immutable bool, args []any, rowCap int, out *SQLiteQueryOutput) error {
	conn, closeAll, err := sqliteConn(ctx, in.Path, immutable)
	if err != nil {
		return err
	}
	defer closeAll()
	rows, err := conn.QueryContext(ctx, in.SQL, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return err
	}
	out.Columns = cols
	out.Rows = [][]any{}
	pg := newPager(0, rowCap, d.Cfg.MaxOutputBytes)
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return err
		}
		for i := range vals {
			vals[i] = sqliteValue(vals[i])
		}
		include, stop := pg.take(vals)
		if include {
			out.Rows = append(out.Rows, vals)
		}
		if stop {
			break
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	out.Count = len(out.Rows)
	out.PageLimitReason = pg.reason
	out.Truncated = pg.truncated
	return nil
}

// sqliteSchema lists the objects of sqlite_schema.
func (d *Deps) sqliteSchema(ctx context.Context, in SQLiteQueryInput, immutable bool, rowCap int, out *SQLiteQueryOutput) error {
	conn, closeAll, err := sqliteConn(ctx, in.Path, immutable)
	if err != nil {
		return err
	}
	defer closeAll()
	rows, err := conn.QueryContext(ctx, `SELECT name, type, tbl_name, sql FROM sqlite_schema WHERE name NOT LIKE 'sqlite\_%' ESCAPE '\' ORDER BY type, name`)
	if err != nil {
		return err
	}
	var all []SQLiteTable
	for rows.Next() {
		var t SQLiteTable
		var s sql.NullString
		if err := rows.Scan(&t.Name, &t.Type, &t.TblName, &s); err != nil {
			rows.Close()
			return err
		}
		t.SQL = s.String
		all = append(all, t)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if in.RowCounts {
		for i := range all {
			if all[i].Type != "table" {
				continue
			}
			var n int64
			q := `SELECT count(*) FROM "` + strings.ReplaceAll(all[i].Name, `"`, `""`) + `"`
			if err := conn.QueryRowContext(ctx, q).Scan(&n); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				continue // a virtual table whose module is missing has no count
			}
			all[i].RowCount = &n
		}
	}
	page, truncated, _, reason := pageSlice(all, 0, rowCap, d.Cfg.MaxOutputBytes)
	out.Tables = page
	out.Count = len(page)
	out.PageLimitReason = reason
	out.Truncated = truncated
	return nil
}
