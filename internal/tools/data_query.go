package tools

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/itchyny/gojq"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.yaml.in/yaml/v3"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

const (
	// maxDataQueryFile is the largest file data_query reads.
	maxDataQueryFile = 32 << 20
	// maxDataQueryResults is the most results data_query returns.
	maxDataQueryResults = 10000
)

// dataQueryTimeout bounds one query (a variable so that tests can shorten it).
var dataQueryTimeout = 30 * time.Second

// registerDataQuery defines data_query.
func registerDataQuery(r *Registry, d *Deps) {
	add(r, groupFiles, &mcp.Tool{
		Name:  "data_query",
		Title: "Query structured data",
		Description: "Read a JSON, JSONL, YAML, CSV, TSV or INI file and run a jq expression (query, default .) on it; results is the array of values the expression produced (at most max_results). " +
			"format auto decides by extension, then JSON, then YAML. JSONL is read as an array of JSON values (blank lines skipped), YAML as the single document's value (or an array for multiple documents, null if empty), CSV and TSV as objects keyed by the header row (header true) or arrays of strings, and INI as a map of string values grouped by section (keys before the first section at the top level; ; and # comments, = or : separator). " +
			"$ENV, env, input and inputs are not available. Files over 32 MiB are refused; a query stops after 30 seconds.",
		Annotations: readOnly(),
	}, d.dataQuery)
}

// DataQueryInput is the input of data_query.
type DataQueryInput struct {
	Path       string `json:"path" jsonschema:"file to read"`
	Query      string `json:"query,omitempty" jsonschema:"jq expression (default .)"`
	Format     string `json:"format,omitempty" jsonschema:"auto (default), json, jsonl, yaml, csv, tsv or ini"`
	Header     *bool  `json:"header,omitempty" jsonschema:"CSV and TSV: use the first row as keys (default true)"`
	MaxResults int    `json:"max_results,omitempty" jsonschema:"most results to return (default 100, max 10000; larger values are an error)"`
}

// PathArgs passes the file to the policy check as a read target.
func (in DataQueryInput) PathArgs() (read, write []string) { return []string{in.Path}, nil }

// DataQueryOutput is the output of data_query.
type DataQueryOutput struct {
	Format          string `json:"format" jsonschema:"the format the file was read as"`
	Results         []any  `json:"results" jsonschema:"the values the jq expression produced"`
	Count           int    `json:"count" jsonschema:"number of results returned"`
	PageLimitReason string `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool   `json:"truncated,omitempty" jsonschema:"more results existed than max_results or the output limit allowed"`
}

// AuditSummary reports the amount returned.
func (o DataQueryOutput) AuditSummary() map[string]any {
	return map[string]any{"format": o.Format, "count": o.Count}
}

// dataFormatByExt maps a file extension to a data_query format.
var dataFormatByExt = map[string]string{
	".json": "json", ".jsonl": "jsonl", ".ndjson": "jsonl", ".yaml": "yaml", ".yml": "yaml",
	".csv": "csv", ".tsv": "tsv", ".ini": "ini", ".conf": "ini", ".cfg": "ini",
}

func (d *Deps) dataQuery(ctx context.Context, _ *mcp.CallToolRequest, in DataQueryInput) (*mcp.CallToolResult, DataQueryOutput, error) {
	out := DataQueryOutput{Results: []any{}}
	if in.Path == "" {
		return nil, out, failure.Errorf(failure.Invalid, "path is required")
	}
	format := strings.ToLower(in.Format)
	switch format {
	case "", "auto", "json", "jsonl", "yaml", "csv", "tsv", "ini":
	default:
		return nil, out, failure.Errorf(failure.Invalid, "format must be auto, json, jsonl, yaml, csv, tsv or ini, not %q", in.Format)
	}
	maxResults, err := boundedArg("max_results", in.MaxResults, 100, maxDataQueryResults, "")
	if err != nil {
		return nil, out, err
	}
	expr := in.Query
	if strings.TrimSpace(expr) == "" {
		expr = "."
	}
	parsed, err := gojq.Parse(expr)
	if err != nil {
		return nil, out, failure.Errorf(failure.Invalid, "query: %w", err)
	}
	code, err := gojq.Compile(parsed,
		gojq.WithEnvironLoader(func() []string { return nil }),
		gojq.WithInputIter(errInputIter{}),
	)
	if err != nil {
		return nil, out, failure.Errorf(failure.Invalid, "query: %w", err)
	}

	data, err := readLimitedFile(ctx, in.Path, maxDataQueryFile)
	if err != nil {
		return nil, out, err
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if format == "" || format == "auto" {
		format = dataFormatByExt[strings.ToLower(filepath.Ext(in.Path))]
	}
	header := in.Header == nil || *in.Header
	var doc any
	if format == "" {
		if doc, err = parseJSONValue(data); err == nil {
			format = "json"
		} else if doc, err = parseYAMLDocs(data); err == nil {
			format = "yaml"
		} else {
			return nil, out, failure.Errorf(failure.Invalid, "format could not be decided: not JSON or YAML: %w", err)
		}
	} else if doc, err = parseData(format, data, header); err != nil {
		return nil, out, failure.Errorf(failure.Invalid, "%s: %w", format, err)
	}
	out.Format = format

	ctx, cancel := context.WithTimeout(ctx, dataQueryTimeout)
	defer cancel()
	pg := newPager(0, maxResults, d.Cfg.MaxOutputBytes)
	iter := code.RunWithContext(ctx, doc)
	for {
		v, ok := iter.Next()
		if !ok {
			break
		}
		if err, isErr := v.(error); isErr {
			if ctx.Err() != nil {
				return nil, out, fmt.Errorf("query stopped: %w", ctx.Err())
			}
			return nil, out, failure.Errorf(failure.Invalid, "query: %w", err)
		}
		include, stop := pg.take(v)
		if include {
			out.Results = append(out.Results, v)
		}
		if stop {
			break
		}
	}
	out.Count = len(out.Results)
	out.PageLimitReason = pg.reason
	out.Truncated = pg.truncated
	return nil, out, nil
}

// errInputIter makes input and inputs fail instead of reading anything.
type errInputIter struct{}

func (errInputIter) Next() (any, bool) { return errors.New("input and inputs are not available"), true }

// readLimitedFile reads a regular file of at most limit bytes.
func readLimitedFile(ctx context.Context, path string, limit int64) ([]byte, error) {
	f, info, err := openRegular(path, "data_query")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if info.Size() > limit {
		return nil, failure.Errorf(failure.Invalid, "%s is %d bytes, over the %d MiB limit", path, info.Size(), limit>>20)
	}
	data, err := io.ReadAll(io.LimitReader(ctxReader{ctx, f}, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, failure.Errorf(failure.Invalid, "%s is over the %d MiB limit", path, limit>>20)
	}
	return data, nil
}

func parseData(format string, data []byte, header bool) (any, error) {
	switch format {
	case "json":
		return parseJSONValue(data)
	case "jsonl":
		return parseJSONLines(data)
	case "yaml":
		return parseYAMLDocs(data)
	case "csv":
		return parseDelimited(data, ',', header)
	case "tsv":
		return parseDelimited(data, '\t', header)
	case "ini":
		return parseINI(data)
	}
	return nil, failure.Errorf(failure.Invalid, "unknown format %q", format)
}

// parseJSONValue reads exactly one JSON value, keeping integers exact.
func parseJSONValue(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("unexpected data after the JSON value")
	}
	return normalizeData(v), nil
}

func parseJSONLines(data []byte) (any, error) {
	rows := []any{}
	for i, line := range bytes.Split(data, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		v, err := parseJSONValue(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		rows = append(rows, v)
	}
	return rows, nil
}

// parseYAMLDocs reads every document: one gives its value, several an array, none null.
func parseYAMLDocs(data []byte) (any, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var docs []any
	for {
		var v any
		if err := dec.Decode(&v); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		docs = append(docs, normalizeData(v))
	}
	switch len(docs) {
	case 0:
		return nil, nil
	case 1:
		return docs[0], nil
	}
	return docs, nil
}

func parseDelimited(data []byte, comma rune, header bool) (any, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.Comma = comma
	r.FieldsPerRecord = -1
	r.LazyQuotes = comma == '\t'
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if !header {
		rows := make([]any, len(records))
		for i, rec := range records {
			fields := make([]any, len(rec))
			for j, f := range rec {
				fields[j] = f
			}
			rows[i] = fields
		}
		return rows, nil
	}
	rows := []any{}
	if len(records) == 0 {
		return rows, nil
	}
	keys := records[0]
	for i, rec := range records[1:] {
		if len(rec) != len(keys) {
			return nil, fmt.Errorf("row %d has %d fields, the header has %d", i+2, len(rec), len(keys))
		}
		obj := make(map[string]any, len(keys))
		for j, k := range keys {
			obj[k] = rec[j]
		}
		rows = append(rows, obj)
	}
	return rows, nil
}

// parseINI reads sections of key = value lines. Keys before the first section go to the top level;
// a repeated key takes the later value and a repeated section is merged.
func parseINI(data []byte) (any, error) {
	root := map[string]any{}
	cur := root
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == ';' || line[0] == '#' {
			continue
		}
		if line[0] == '[' {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("line %d: section without ]", i+1)
			}
			name := strings.TrimSpace(line[1 : len(line)-1])
			sec, ok := root[name].(map[string]any)
			if !ok {
				sec = map[string]any{}
				root[name] = sec
			}
			cur = sec
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx < 0 {
			idx = strings.IndexByte(line, ':')
		}
		if idx < 0 {
			cur[line] = ""
			continue
		}
		cur[strings.TrimSpace(line[:idx])] = strings.TrimSpace(line[idx+1:])
	}
	return root, nil
}

// normalizeData turns decoded JSON and YAML values into the types gojq accepts.
func normalizeData(v any) any {
	switch x := v.(type) {
	case json.Number:
		if n, err := strconv.ParseInt(x.String(), 10, 64); err == nil && n >= math.MinInt && n <= math.MaxInt {
			return int(n)
		}
		if b, ok := new(big.Int).SetString(x.String(), 10); ok {
			return b
		}
		f, _ := strconv.ParseFloat(x.String(), 64)
		return f
	case uint64:
		if x <= math.MaxInt {
			return int(x)
		}
		return new(big.Int).SetUint64(x)
	case int64:
		return int(x)
	case int32:
		return int(x)
	case uint:
		return normalizeData(uint64(x))
	case float32:
		return float64(x)
	case time.Time:
		return x.Format(time.RFC3339Nano)
	case []byte:
		return string(x)
	case []any:
		for i := range x {
			x[i] = normalizeData(x[i])
		}
		return x
	case map[string]any:
		for k, e := range x {
			x[k] = normalizeData(e)
		}
		return x
	case map[any]any:
		m := make(map[string]any, len(x))
		for k, e := range x {
			m[fmt.Sprint(k)] = normalizeData(e)
		}
		return m
	}
	return v
}
