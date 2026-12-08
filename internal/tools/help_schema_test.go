package tools

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/bridge"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// Help topics name limit fields in backticks. A name that contains "truncated"
// or ends with "_bytes" must be a property of some registered tool's input or
// output schema, including nested properties. A span counts when it is an
// identifier, or an identifier followed by ':' (the `name: value` form, such
// as `truncated: true`).
func TestHelpLimitFieldsAreSchemaFields(t *testing.T) {
	fields := helpLimitFields(t)
	if len(fields) == 0 {
		t.Fatal("no truncation or byte-size fields found in help topics")
	}
	names := registeredSchemaFields(t)
	if !names["truncated"] || !names["max_bytes"] || !names["memory_bytes"] || !names["data_truncated"] {
		t.Fatalf("schema fields were not collected (have %d names)", len(names))
	}
	var missing []string
	for _, f := range fields {
		if !names[f.name] {
			missing = append(missing, fmt.Sprintf("help/%s:%d: %s", f.file, f.line, f.name))
		}
	}
	if len(missing) > 0 {
		t.Errorf("not a field of any registered tool schema:\n%s", strings.Join(missing, "\n"))
	}
}

type helpField struct {
	file string
	line int
	name string
}

func helpLimitFields(t *testing.T) []helpField {
	t.Helper()
	entries, err := helpFS.ReadDir("help")
	if err != nil {
		t.Fatal(err)
	}
	slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	var out []helpField
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		b, err := helpFS.ReadFile(path.Join("help", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(b), "\n") {
			rest := line
			for {
				start := strings.IndexByte(rest, '`')
				if start < 0 || start+1 >= len(rest) {
					break
				}
				// A fence (```) is not an inline span.
				if rest[start+1] == '`' {
					rest = rest[start+1:]
					continue
				}
				end := strings.IndexByte(rest[start+1:], '`')
				if end < 0 {
					break
				}
				span := rest[start+1 : start+1+end]
				rest = rest[start+1+end+1:]
				if name, ok := helpLimitField(span); ok {
					out = append(out, helpField{file: e.Name(), line: i + 1, name: name})
				}
			}
		}
	}
	return out
}

// helpLimitField returns the field name in an inline-code span when the span
// is that name, or that name followed by ':' and more text.
func helpLimitField(span string) (string, bool) {
	span = strings.TrimSpace(span)
	if span == "" || !isIdentStart(span[0]) {
		return "", false
	}
	i := 1
	for i < len(span) && isIdentCont(span[i]) {
		i++
	}
	if i != len(span) && span[i] != ':' {
		return "", false
	}
	name := span[:i]
	if strings.Contains(name, "truncated") || strings.HasSuffix(name, "_bytes") {
		return name, true
	}
	return "", false
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')
}

func isIdentCont(c byte) bool {
	return isIdentStart(c) || (c >= '0' && c <= '9')
}

// registeredSchemaFields collects property names from the input and output
// schemas of every tool definitions registers, including tools of other OSes,
// and of the transfer tools that bridge adds (help/transfer.md describes them).
func registeredSchemaFields(t *testing.T) map[string]bool {
	t.Helper()
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	srv := mcp.NewServer(&mcp.Implementation{Name: "backscratcher", Version: "test"}, nil)
	definitions(d, true).Register(srv)
	cs := testutil.Connect(t, srv, nil)
	names := map[string]bool{}
	var cursor string
	for {
		res, err := cs.ListTools(t.Context(), &mcp.ListToolsParams{Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		for _, tool := range res.Tools {
			collectSchemaFields(tool.InputSchema, names)
			collectSchemaFields(tool.OutputSchema, names)
		}
		if res.NextCursor == "" {
			break
		}
		if res.NextCursor == cursor {
			t.Fatal("ListTools returned the same cursor")
		}
		cursor = res.NextCursor
	}
	for _, schema := range []func() (*jsonschema.Schema, error){
		func() (*jsonschema.Schema, error) { return jsonschema.For[bridge.TransferInput](nil) },
		func() (*jsonschema.Schema, error) { return jsonschema.For[bridge.TransferOutput](nil) },
	} {
		s, err := schema()
		if err != nil {
			t.Fatal(err)
		}
		collectSchemaFields(s, names)
	}
	return names
}

func collectSchemaFields(schema any, names map[string]bool) {
	if schema == nil {
		return
	}
	raw, err := json.Marshal(schema)
	if err != nil || len(raw) == 0 || string(raw) == "null" {
		return
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return
	}
	walkSchema(v, names)
}

func walkSchema(v any, names map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		if props, ok := x["properties"].(map[string]any); ok {
			for name, sub := range props {
				names[name] = true
				walkSchema(sub, names)
			}
		}
		for _, key := range []string{
			"items", "additionalProperties", "additionalItems", "contains",
			"not", "if", "then", "else", "contentSchema",
			"unevaluatedProperties", "unevaluatedItems", "propertyNames",
		} {
			if sub, ok := x[key]; ok {
				walkSchema(sub, names)
			}
		}
		for _, key := range []string{"allOf", "anyOf", "oneOf", "prefixItems"} {
			if arr, ok := x[key].([]any); ok {
				for _, sub := range arr {
					walkSchema(sub, names)
				}
			}
		}
		for _, key := range []string{"$defs", "definitions", "patternProperties", "dependentSchemas"} {
			if m, ok := x[key].(map[string]any); ok {
				for _, sub := range m {
					walkSchema(sub, names)
				}
			}
		}
	case []any:
		for _, sub := range x {
			walkSchema(sub, names)
		}
	}
}
