package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func dqWrite(t *testing.T, name, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func dqRun(t *testing.T, in DataQueryInput) DataQueryOutput {
	t.Helper()
	_, out, err := duDeps().dataQuery(t.Context(), nil, in)
	if err != nil {
		t.Fatalf("%+v: %v", in, err)
	}
	return out
}

func TestDataQueryFormats(t *testing.T) {
	no := false
	cases := []struct {
		name, file, text, query string
		header                  *bool
		format, want            string
	}{
		{"json", "a.json", `{"a":[1,2,{"b":"x"}],"big":12345678901234567890}`, ".a[2].b, .big", nil, "json", `["x",12345678901234567890]`},
		{"jsonl", "a.jsonl", "{\"n\":1}\n\n{\"n\":2}\r\n", "map(.n)", nil, "jsonl", `[[1,2]]`},
		{"ndjson", "a.ndjson", "1\n2\n", "length", nil, "jsonl", `[2]`},
		{"yaml", "a.yml", "a: 1\nb:\n  - x\n  - y\n1: one\n", ".b, .[\"1\"]", nil, "yaml", `[["x","y"],"one"]`},
		{"yaml multi", "a.yaml", "a: 1\n---\na: 2\n", "map(.a)", nil, "yaml", `[[1,2]]`},
		{"csv", "a.csv", "id,name\n1,x\n2,y\n", "map(.name)", nil, "csv", `[["x","y"]]`},
		{"csv noheader", "a.csv", "1,x\n2,y\n", ".[1][0]", &no, "csv", `["2"]`},
		{"tsv", "a.tsv", "id\tname\n1\tx\n", ".[0].id", nil, "tsv", `["1"]`},
		{"ini", "a.conf", "top=1\n; c\n[s]\nk = v\nk = w\n[t]\nx: y\n", ".top, .s.k, .t.x", nil, "ini", `["1","w","y"]`},
		{"auto json", "a.dat", `{"a":1}`, ".a", nil, "json", `[1]`},
		{"auto yaml", "a.dat", "a: 1\n", ".a", nil, "yaml", `[1]`},
		{"explicit", "a.txt", "a,b\n1,2\n", ".[0].b", nil, "csv", `["2"]`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := DataQueryInput{Path: dqWrite(t, c.file, c.text), Query: c.query, Header: c.header}
			if c.name == "explicit" {
				in.Format = "csv"
			}
			out := dqRun(t, in)
			if out.Format != c.format {
				t.Errorf("format %q, want %q", out.Format, c.format)
			}
			if got := jsonString(t, out.Results); got != c.want {
				t.Errorf("results %s, want %s", got, c.want)
			}
		})
	}
}

func TestDataQueryErrors(t *testing.T) {
	d := duDeps()
	good := dqWrite(t, "a.json", `{"a":1}`)
	for name, in := range map[string]DataQueryInput{
		"no path":     {},
		"bad format":  {Path: good, Format: "xml"},
		"bad max":     {Path: good, MaxResults: 10001},
		"neg max":     {Path: good, MaxResults: -1},
		"bad query":   {Path: good, Query: ".["},
		"input":       {Path: good, Query: "input"},
		"inputs":      {Path: good, Query: "[inputs]"},
		"bad jsonl":   {Path: dqWrite(t, "a.jsonl", "1\n{\n"), Format: "jsonl"},
		"ragged csv":  {Path: dqWrite(t, "a.csv", "a,b\n1\n")},
		"missing":     {Path: filepath.Join(t.TempDir(), "none.json")},
		"directory":   {Path: t.TempDir()},
		"trailing":    {Path: dqWrite(t, "b.json", `{} {}`)},
		"bad ini":     {Path: dqWrite(t, "a.ini", "[x\n")},
		"eval error":  {Path: good, Query: ".a.b.c"},
		"undecidable": {Path: dqWrite(t, "a.dat", "a: [\n")},
	} {
		if _, _, err := d.dataQuery(t.Context(), nil, in); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestDataQueryEnvEmpty(t *testing.T) {
	t.Setenv("DQ_SECRET", "value")
	p := dqWrite(t, "a.json", `1`)
	for _, q := range []string{`$ENV | length`, `env | length`, `$ENV.DQ_SECRET`} {
		out := dqRun(t, DataQueryInput{Path: p, Query: q})
		if len(out.Results) != 1 || (out.Results[0] != 0 && out.Results[0] != nil) {
			t.Errorf("%s: %v", q, out.Results)
		}
	}
}

func TestDataQueryMaxResults(t *testing.T) {
	p := dqWrite(t, "a.json", `[1,2,3,4,5]`)
	out := dqRun(t, DataQueryInput{Path: p, Query: ".[]", MaxResults: 2})
	if out.Count != 2 || !out.Truncated {
		t.Errorf("%+v", out)
	}
	out = dqRun(t, DataQueryInput{Path: p, Query: ".[]", MaxResults: 5})
	if out.Count != 5 || out.Truncated {
		t.Errorf("%+v", out)
	}
	out = dqRun(t, DataQueryInput{Path: p, Query: "empty"})
	if out.Count != 0 || out.Results == nil {
		t.Errorf("%+v", out)
	}
}

func TestDataQuerySizeLimit(t *testing.T) {
	p := filepath.Join(t.TempDir(), "big.json")
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(maxDataQueryFile + 1); err != nil {
		f.Close()
		t.Skipf("cannot make a sparse file: %v", err)
	}
	f.Close()
	if _, _, err := duDeps().dataQuery(t.Context(), nil, DataQueryInput{Path: p}); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Errorf("err = %v", err)
	}
}

func TestDataQueryTimeoutAndCancel(t *testing.T) {
	p := dqWrite(t, "a.json", `1`)
	old := dataQueryTimeout
	dataQueryTimeout = 200 * time.Millisecond
	defer func() { dataQueryTimeout = old }()
	start := time.Now()
	if _, _, err := duDeps().dataQuery(t.Context(), nil, DataQueryInput{Path: p, Query: "until(false; .)"}); err == nil {
		t.Error("endless query finished")
	}
	if time.Since(start) > 10*time.Second {
		t.Error("timeout too slow")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := duDeps().dataQuery(ctx, nil, DataQueryInput{Path: p, Query: "until(false; .)"}); err == nil {
		t.Error("cancelled query finished")
	}
}

func TestDataQueryPathArgs(t *testing.T) {
	in := DataQueryInput{Path: "x.json"}
	if r, w := in.PathArgs(); len(r) != 1 || r[0] != "x.json" || len(w) != 0 {
		t.Errorf("PathArgs = %v, %v", r, w)
	}
}

func jsonString(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
