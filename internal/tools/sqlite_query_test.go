package tools

import (
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// sqliteFixture makes a database with tables t (3 rows, one with a BLOB) and u, and a view v.
func sqliteFixture(t *testing.T, wal bool) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "fix.db")
	db, err := sql.Open("sqlite", p)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	stmts := []string{
		`CREATE TABLE t (id INTEGER PRIMARY KEY, name TEXT, score REAL, data BLOB)`,
		`INSERT INTO t VALUES (1,'a',1.5,x'00010203'), (2,'b',2.5,NULL), (3,'c',NULL,NULL)`,
		`CREATE TABLE u (x)`,
		`CREATE VIEW v AS SELECT name FROM t`,
	}
	if wal {
		stmts = append([]string{`PRAGMA journal_mode=WAL`}, stmts...)
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func sqRun(t *testing.T, in SQLiteQueryInput) SQLiteQueryOutput {
	t.Helper()
	_, out, err := duDeps().sqliteQuery(t.Context(), nil, in)
	if err != nil {
		t.Fatalf("%+v: %v", in, err)
	}
	return out
}

func TestSQLiteQueryArgs(t *testing.T) {
	d := duDeps()
	p := filepath.Join(t.TempDir(), "missing.db")
	for name, in := range map[string]SQLiteQueryInput{
		"no path":    {},
		"max":        {Path: p, MaxRows: 10001},
		"neg max":    {Path: p, MaxRows: -1},
		"bad param":  {Path: p, SQL: "select ?", Params: []any{[]any{1}}},
		"params":     {Path: p, Params: []any{1}},
		"insert":     {Path: p, SQL: "insert into t values (1)"},
		"two":        {Path: p, SQL: "select 1; select 2"},
		"attach":     {Path: p, SQL: "attach 'x' as y"},
		"missing db": {Path: p, SQL: "select 1"},
		"directory":  {Path: t.TempDir(), SQL: "select 1"},
	} {
		if _, _, err := d.sqliteQuery(t.Context(), nil, in); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := os.Stat(p); err == nil {
		t.Error("a missing database was created")
	}
}

func TestSQLiteCheckStatement(t *testing.T) {
	ok := []string{"select 1", " -- c\n select 1;", "/* x */ with a as (select 1) select * from a", "select ';'", "select 'a''; drop'", "select \"a;b\" ; ", "pragma table_info(t)", "explain select 1", "values (1)", "(select 1)"}
	bad := []string{"", "insert into t values(1)", "select 1; select 2", "select 1;--\ndrop table t", "delete from t", "attach 'a' as b", "create table x(a)", "pragma foo=1; select 1", "begin"}
	for _, q := range ok {
		if err := checkSQLiteStatement(q); err != nil {
			t.Errorf("%q: %v", q, err)
		}
	}
	for _, q := range bad {
		if err := checkSQLiteStatement(q); err == nil {
			t.Errorf("%q accepted", q)
		}
	}
}

func TestSQLiteQueryRows(t *testing.T) {
	p := sqliteFixture(t, false)
	out := sqRun(t, SQLiteQueryInput{Path: p, SQL: "SELECT id, name, score, data FROM t ORDER BY id"})
	if out.Count != 3 || out.Truncated || out.Immutable || strings.Join(out.Columns, ",") != "id,name,score,data" {
		t.Fatalf("%+v", out)
	}
	if got := jsonString(t, out.Rows); got != `[[1,"a",1.5,"blob(4 bytes) 0x00010203"],[2,"b",2.5,null],[3,"c",null,null]]` {
		t.Errorf("rows %s", got)
	}
	out = sqRun(t, SQLiteQueryInput{Path: p, SQL: "SELECT name FROM t WHERE id > ? AND name <> ?", Params: []any{float64(1), "c"}})
	if jsonString(t, out.Rows) != `[["b"]]` {
		t.Errorf("params: %+v", out)
	}
	out = sqRun(t, SQLiteQueryInput{Path: p, SQL: "SELECT id FROM t", MaxRows: 2})
	if out.Count != 2 || !out.Truncated {
		t.Errorf("max_rows: %+v", out)
	}
	out = sqRun(t, SQLiteQueryInput{Path: p, SQL: "SELECT id FROM t WHERE 0"})
	if out.Count != 0 || out.Rows == nil {
		t.Errorf("empty: %+v", out)
	}
	out = sqRun(t, SQLiteQueryInput{Path: p, SQL: "PRAGMA table_info(t)"})
	if out.Count != 4 {
		t.Errorf("pragma: %+v", out)
	}
	out = sqRun(t, SQLiteQueryInput{Path: p, SQL: "EXPLAIN QUERY PLAN SELECT * FROM t"})
	if out.Count == 0 {
		t.Errorf("explain: %+v", out)
	}
}

// Statements that pass the keyword check but write or reach other files must still fail.
func TestSQLiteQueryRefusals(t *testing.T) {
	p := sqliteFixture(t, false)
	before, _ := os.ReadFile(p)
	other := filepath.Join(t.TempDir(), "other.db")
	for _, q := range []string{
		"WITH x AS (SELECT 1) DELETE FROM t",
		"WITH x AS (SELECT 1) INSERT INTO t(id) SELECT 9",
		"PRAGMA user_version = 5",
		"PRAGMA query_only = 0",
		"PRAGMA writable_schema = 1",
		"PRAGMA journal_mode = DELETE",
		"EXPLAIN INSERT INTO t(id) VALUES (9)",
		"SELECT load_extension('x')",
		"SELECT 1 WHERE 0 /* ; */ ; ATTACH '" + other + "' AS o",
		"SELECT 1;ATTACH '" + other + "' AS o",
	} {
		if _, _, err := duDeps().sqliteQuery(t.Context(), nil, SQLiteQueryInput{Path: p, SQL: q}); err == nil {
			t.Errorf("accepted %q", q)
		}
	}
	if _, err := os.Stat(other); err == nil {
		t.Error("ATTACH created a file")
	}
	after, _ := os.ReadFile(p)
	if string(before) != string(after) {
		t.Error("the database changed")
	}
	out := sqRun(t, SQLiteQueryInput{Path: p, SQL: "SELECT count(*) FROM t"})
	if jsonString(t, out.Rows) != `[[3]]` {
		t.Errorf("%+v", out)
	}
}

func TestSQLiteQuerySchema(t *testing.T) {
	p := sqliteFixture(t, false)
	out := sqRun(t, SQLiteQueryInput{Path: p})
	names := map[string]string{}
	for _, tb := range out.Tables {
		names[tb.Name] = tb.Type
		if tb.RowCount != nil {
			t.Errorf("row_count without row_counts: %+v", tb)
		}
	}
	if names["t"] != "table" || names["u"] != "table" || names["v"] != "view" || out.Count != len(out.Tables) {
		t.Errorf("%+v", out)
	}
	out = sqRun(t, SQLiteQueryInput{Path: p, RowCounts: true})
	for _, tb := range out.Tables {
		switch tb.Name {
		case "t":
			if tb.RowCount == nil || *tb.RowCount != 3 || !strings.Contains(tb.SQL, "CREATE TABLE") {
				t.Errorf("t: %+v", tb)
			}
		case "u":
			if tb.RowCount == nil || *tb.RowCount != 0 {
				t.Errorf("u: %+v", tb)
			}
		case "v":
			if tb.RowCount != nil {
				t.Errorf("v: %+v", tb)
			}
		}
	}
}

func TestSQLiteQueryTimeout(t *testing.T) {
	p := sqliteFixture(t, false)
	old := sqliteQueryTimeout
	sqliteQueryTimeout = 300 * time.Millisecond
	defer func() { sqliteQueryTimeout = old }()
	start := time.Now()
	_, _, err := duDeps().sqliteQuery(t.Context(), nil, SQLiteQueryInput{Path: p, SQL: "WITH RECURSIVE c(x) AS (SELECT 1 UNION ALL SELECT x+1 FROM c) SELECT count(*) FROM c"})
	if err == nil {
		t.Fatal("endless query finished")
	}
	if time.Since(start) > 15*time.Second {
		t.Error("timeout too slow")
	}
}

// A WAL database in a directory that cannot be written has no -shm file and cannot create one.
func TestSQLiteQueryImmutableFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permissions do not stop file creation the same way on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	p := sqliteFixture(t, true)
	dir := filepath.Dir(p)
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(p + suffix); err == nil {
			t.Skipf("%s left behind", suffix)
		}
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Skip(err)
	}
	defer os.Chmod(dir, 0o700)
	out := sqRun(t, SQLiteQueryInput{Path: p, SQL: "SELECT count(*) FROM t"})
	if jsonString(t, out.Rows) != `[[3]]` {
		t.Fatalf("%+v", out)
	}
	if runtime.GOOS == "linux" && !out.Immutable {
		t.Error("the immutable fallback was not used")
	}
}

func TestSQLiteQueryWALWritable(t *testing.T) {
	p := sqliteFixture(t, true)
	out := sqRun(t, SQLiteQueryInput{Path: p, SQL: "SELECT count(*) FROM t"})
	if out.Immutable || jsonString(t, out.Rows) != `[[3]]` {
		t.Errorf("%+v", out)
	}
}

func TestSQLiteQueryPathArgs(t *testing.T) {
	in := SQLiteQueryInput{Path: "x.db"}
	if r, w := in.PathArgs(); len(r) != 1 || r[0] != "x.db" || len(w) != 0 {
		t.Errorf("PathArgs = %v, %v", r, w)
	}
}
