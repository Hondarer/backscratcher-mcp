package server

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

var investigateTools = []string{"fs_diff", "fs_du", "log_read_file", "archive_list", "archive_read"}

// connectInvestigate connects with the given restrictions and a mutated configuration.
func connectInvestigate(t *testing.T, po policy.Options, mutate func(*config.Config)) *mcp.ClientSession {
	t.Helper()
	cfg := config.Default()
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	cfg.Policy = po
	if mutate != nil {
		mutate(&cfg)
	}
	al, err := audit.Open(cfg.LogFile)
	if err != nil {
		t.Fatal(err)
	}
	pol, err := NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	s, closeServer := New(cfg, Session{Policy: pol, Audit: al})
	t.Cleanup(func() {
		closeServer()
		al.Close()
	})
	return testutil.Connect(t, s, nil)
}

func writeBytes(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func gz(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Write(data)
	zw.Close()
	return buf.Bytes()
}

func tarOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for name, body := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte(body))
	}
	tw.Close()
	return buf.Bytes()
}

func zipOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	zw.Close()
	return buf.Bytes()
}

type invMatches struct {
	Matches []struct {
		Path string `json:"path"`
		Line int    `json:"line"`
		Text string `json:"text"`
	} `json:"matches"`
	FilesScanned int  `json:"files_scanned"`
	Truncated    bool `json:"truncated"`
	NextOffset   int  `json:"next_offset"`
}

type invRead struct {
	Content string `json:"content"`
	Matches []struct {
		Line int    `json:"line"`
		Text string `json:"text"`
	} `json:"matches"`
	LinesReturned     int    `json:"lines_returned"`
	EOF               bool   `json:"eof"`
	Truncated         bool   `json:"truncated"`
	NextLineStart     int    `json:"next_line_start"`
	DecompressedBytes int64  `json:"decompressed_bytes"`
	Warning           string `json:"warning"`
}

type invList struct {
	Format  string `json:"format"`
	Entries []struct {
		Name string `json:"name"`
		Type string `json:"type"`
		Size int64  `json:"size"`
	} `json:"entries"`
	TotalEntries int  `json:"total_entries"`
	Truncated    bool `json:"truncated"`
	NextOffset   int  `json:"next_offset"`
}

type invDiff struct {
	Identical bool   `json:"identical"`
	Diff      string `json:"diff"`
	Hunks     int    `json:"hunks"`
	Truncated bool   `json:"truncated"`
}

// The tools are read-only: they stay in read-only mode and carry the read-only annotation.
func TestInvestigateToolsReadOnly(t *testing.T) {
	cs := connectInvestigate(t, policy.Options{ReadOnly: true}, nil)
	res, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]*mcp.Tool{}
	for _, tool := range res.Tools {
		found[tool.Name] = tool
	}
	for _, name := range investigateTools {
		tool := found[name]
		if tool == nil {
			t.Errorf("%s is not exposed in read-only mode", name)
			continue
		}
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s lacks the read-only annotation", name)
		}
	}
	// The groups still select them.
	names := testutil.ToolSet(t, connectInvestigate(t, policy.Options{Tools: "all,-admin,-files"}, nil))
	for _, name := range investigateTools {
		if names[name] {
			t.Errorf("%s stays exposed although its group is off", name)
		}
	}
}

func TestInvestigateEndToEnd(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{"logs/app.log": "start\nERROR disk full\nend\n", "notes.txt": "hello\n"}
	tarPath := writeBytes(t, dir, "x.tar", tarOf(t, files))
	tgzPath := writeBytes(t, dir, "x.tar.gz", gz(t, tarOf(t, files)))
	zipPath := writeBytes(t, dir, "x.zip", zipOf(t, files))
	gzPath := writeBytes(t, dir, "app.log.1.gz", gz(t, []byte("old line\nERROR old\n")))
	logPath := writeBytes(t, dir, "app.log", []byte("new line\nERROR new\n"))
	cs := connect(t)

	for _, p := range []string{tarPath, tgzPath, zipPath} {
		list := testutil.Call[invList](t, cs, "archive_list", map[string]any{"path": p})
		if list.TotalEntries != 2 || len(list.Entries) != 2 {
			t.Errorf("%s: %+v", p, list)
		}
		list = testutil.Call[invList](t, cs, "archive_list", map[string]any{"path": p, "glob": "*.log"})
		if len(list.Entries) != 1 || list.Entries[0].Name != "logs/app.log" || list.Entries[0].Size != 26 {
			t.Errorf("%s glob: %+v", p, list)
		}
		rd := testutil.Call[invRead](t, cs, "archive_read", map[string]any{"path": p, "entry": "logs/app.log", "grep": "error"})
		if len(rd.Matches) != 1 || rd.Matches[0].Line != 2 || rd.Matches[0].Text != "ERROR disk full" {
			t.Errorf("%s grep: %+v", p, rd)
		}
		rd = testutil.Call[invRead](t, cs, "archive_read", map[string]any{"path": p, "entry": "notes.txt", "line_numbers": true})
		if rd.Content != "     1\thello\n" || !rd.EOF {
			t.Errorf("%s read: %+v", p, rd)
		}
	}
	rd := testutil.Call[invRead](t, cs, "archive_read", map[string]any{"path": gzPath, "tail_lines": 1})
	if rd.Content != "ERROR old\n" {
		t.Errorf("gz: %+v", rd)
	}

	lf := testutil.Call[invMatches](t, cs, "log_read_file", map[string]any{"path": filepath.Join(dir, "app.log*"), "grep": "error"})
	if lf.FilesScanned != 2 || len(lf.Matches) != 2 {
		t.Errorf("log_read_file: %+v", lf)
	}
	lf = testutil.Call[invMatches](t, cs, "log_read_file", map[string]any{"paths": []string{gzPath, logPath}, "tail_lines": 1})
	if len(lf.Matches) != 2 || lf.Matches[0].Text != "ERROR old" || lf.Matches[1].Text != "ERROR new" {
		t.Errorf("log_read_file tail: %+v", lf)
	}

	a := writeBytes(t, dir, "a.txt", []byte("1\n2\n3\n"))
	b := writeBytes(t, dir, "b.txt", []byte("1\n2\nthree\n"))
	df := testutil.Call[invDiff](t, cs, "fs_diff", map[string]any{"path_a": a, "path_b": b, "context_lines": 0})
	if df.Identical || df.Hunks != 1 || !strings.Contains(df.Diff, "-3\n+three\n") {
		t.Errorf("fs_diff: %+v", df)
	}
	if df := testutil.Call[invDiff](t, cs, "fs_diff", map[string]any{"path_a": a, "path_b": a}); !df.Identical {
		t.Errorf("fs_diff identical: %+v", df)
	}
}

// --allow-read-path confines every file the tools open, including files a glob expands to.
func TestInvestigateAllowReadPath(t *testing.T) {
	base := t.TempDir()
	allowed, outside := filepath.Join(base, "allowed"), filepath.Join(base, "outside")
	os.MkdirAll(allowed, 0o755)
	os.MkdirAll(outside, 0o755)
	okLog := writeBytes(t, allowed, "ok.log", []byte("fine\n"))
	okZip := writeBytes(t, allowed, "ok.zip", zipOf(t, map[string]string{"a.txt": "a\n"}))
	secretLog := writeBytes(t, outside, "secret.log", []byte("hidden\n"))
	secretZip := writeBytes(t, outside, "secret.zip", zipOf(t, map[string]string{"a.txt": "a\n"}))
	cs := connectInvestigate(t, policy.Options{AllowReadPaths: []string{allowed}}, nil)

	if lf := testutil.Call[invMatches](t, cs, "log_read_file", map[string]any{"path": okLog}); len(lf.Matches) != 1 {
		t.Errorf("allowed log: %+v", lf)
	}
	testutil.Call[invList](t, cs, "archive_list", map[string]any{"path": okZip})
	testutil.Call[invRead](t, cs, "archive_read", map[string]any{"path": okZip, "entry": "a.txt"})
	testutil.Call[invDiff](t, cs, "fs_diff", map[string]any{"path_a": okLog, "path_b": okLog})
	testutil.Call[map[string]any](t, cs, "fs_du", map[string]any{"path": allowed})
	okJSON := writeBytes(t, allowed, "ok.json", []byte(`{"a":1}`))
	secretJSON := writeBytes(t, outside, "secret.json", []byte(`{"a":2}`))
	testutil.Call[map[string]any](t, cs, "data_query", map[string]any{"path": okJSON, "query": ".a"})

	for tool, args := range map[string]map[string]any{
		"log_read_file": {"path": secretLog},
		"archive_list":  {"path": secretZip},
		"archive_read":  {"path": secretZip, "entry": "a.txt"},
		"fs_diff":       {"path_a": okLog, "path_b": secretLog},
		"fs_du":         {"path": outside},
		"data_query":    {"path": secretJSON},
		"sqlite_query":  {"path": secretJSON, "sql": "select 1"},
	} {
		if msg := testutil.CallErr(t, cs, tool, args); !strings.Contains(msg, "policy") && !strings.Contains(msg, "allow") {
			t.Errorf("%s outside the allowed path: %q", tool, msg)
		}
	}
	// Any path of paths counts, and a glob whose base is outside is refused.
	testutil.CallErr(t, cs, "log_read_file", map[string]any{"paths": []string{okLog, secretLog}})
	testutil.CallErr(t, cs, "log_read_file", map[string]any{"path": filepath.Join(outside, "*.log")})

	// A link inside the allowed directory that leads out is refused when the glob expands to it.
	if err := os.Symlink(secretLog, filepath.Join(allowed, "link.log")); err == nil {
		if msg := testutil.CallErr(t, cs, "log_read_file", map[string]any{"path": filepath.Join(allowed, "*.log")}); strings.Contains(msg, "hidden") {
			t.Errorf("link leaked: %q", msg)
		}
	}
}

func TestInvestigateRedact(t *testing.T) {
	dir := t.TempDir()
	body := "token SECRET-12345 and password=hunter2\nplain\n"
	logPath := writeBytes(t, dir, "s.log", []byte(body))
	zipPath := writeBytes(t, dir, "s.zip", zipOf(t, map[string]string{"s.txt": body}))
	other := writeBytes(t, dir, "o.log", []byte("token SECRET-99999 and password=other\nplain\n"))
	cs := connectInvestigate(t, redactOpts, nil)

	check := func(what, got string) {
		t.Helper()
		if strings.Contains(got, "SECRET-") || strings.Contains(got, "hunter2") || !strings.Contains(got, "[REDACTED]") {
			t.Errorf("%s: %q", what, got)
		}
	}
	lf := testutil.Call[invMatches](t, cs, "log_read_file", map[string]any{"path": logPath, "grep": "token"})
	check("log_read_file", lf.Matches[0].Text)
	rd := testutil.Call[invRead](t, cs, "archive_read", map[string]any{"path": zipPath, "entry": "s.txt"})
	check("archive_read", rd.Content)
	rd = testutil.Call[invRead](t, cs, "archive_read", map[string]any{"path": zipPath, "entry": "s.txt", "grep": "token"})
	check("archive_read grep", rd.Matches[0].Text)
	df := testutil.Call[invDiff](t, cs, "fs_diff", map[string]any{"path_a": logPath, "path_b": other})
	check("fs_diff", df.Diff)
	msg := testutil.CallErr(t, cs, "archive_read", map[string]any{"path": zipPath, "entry": "SECRET-12345.txt"})
	if strings.Contains(msg, "SECRET-12345") {
		t.Errorf("error text: %q", msg)
	}
}

// A zip, tar.gz and gz bomb are cut at the decompression limit instead of being read to the end.
func TestInvestigateBombProtection(t *testing.T) {
	dir := t.TempDir()
	big := strings.Repeat(strings.Repeat("0", 1023)+"\n", 100*1024) // 100 MiB
	zipPath := writeBytes(t, dir, "bomb.zip", zipOf(t, map[string]string{"big.txt": big}))
	tgzPath := writeBytes(t, dir, "bomb.tar.gz", gz(t, tarOf(t, map[string]string{"big.txt": big})))
	gzPath := writeBytes(t, dir, "bomb.txt.gz", gz(t, []byte(big)))
	cs := connect(t)
	for name, args := range map[string]map[string]any{
		"zip":    {"path": zipPath, "entry": "big.txt", "grep": "never"},
		"tar.gz": {"path": tgzPath, "entry": "big.txt", "grep": "never"},
		"gz":     {"path": gzPath, "grep": "never"},
	} {
		rd := testutil.Call[invRead](t, cs, "archive_read", args)
		if !rd.Truncated || rd.EOF || rd.Warning == "" || rd.DecompressedBytes != 32<<20 {
			t.Errorf("%s: truncated %v eof %v bytes %d", name, rd.Truncated, rd.EOF, rd.DecompressedBytes)
		}
		args["max_decompressed_bytes"] = int64(1) << 40
		if msg := testutil.CallErr(t, cs, "archive_read", args); !strings.Contains(msg, "max_decompressed_bytes must be at most 67108864") {
			t.Errorf("%s above the hard cap: %q", name, msg)
		}
		args["max_decompressed_bytes"] = int64(64 << 20)
		if rd := testutil.Call[invRead](t, cs, "archive_read", args); rd.DecompressedBytes != 64<<20 || !rd.Truncated {
			t.Errorf("%s hard cap: bytes %d truncated %v", name, rd.DecompressedBytes, rd.Truncated)
		}
	}
	// A listing of a zip reads the central directory only.
	if list := testutil.Call[invList](t, cs, "archive_list", map[string]any{"path": zipPath}); list.Entries[0].Size != int64(len(big)) {
		t.Errorf("zip list: %+v", list)
	}
}

// --max-output bounds every result and the tools page with their continuation fields.
func TestInvestigateMaxOutput(t *testing.T) {
	dir := t.TempDir()
	var sb, a, b strings.Builder
	files := map[string]string{}
	for i := range 400 {
		sb.WriteString(strings.Repeat("x", 80) + "\n")
		a.WriteString(strings.Repeat("a", 60) + "\n")
		b.WriteString(strings.Repeat("b", 60) + "\n")
		files[strings.Repeat("n", 40)+string(rune('a'+i%26))+strings.Repeat("m", i%7)+"-"+string(rune('A'+i/26))+".txt"] = "x"
	}
	logPath := writeBytes(t, dir, "big.log", []byte(sb.String()))
	zipPath := writeBytes(t, dir, "big.zip", zipOf(t, map[string]string{"big.txt": sb.String()}))
	listZip := writeBytes(t, dir, "list.zip", zipOf(t, files))
	pa := writeBytes(t, dir, "a.txt", []byte(a.String()))
	pb := writeBytes(t, dir, "b.txt", []byte(b.String()))
	const limit = 4096
	cs := connectInvestigate(t, policy.Options{}, func(c *config.Config) { c.MaxOutputBytes = limit })

	lf := testutil.Call[invMatches](t, cs, "log_read_file", map[string]any{"path": logPath, "max_matches": 2000})
	if !lf.Truncated || lf.NextOffset == 0 || len(lf.Matches) == 0 || len(lf.Matches) >= 400 {
		t.Errorf("log_read_file: %d matches, truncated %v", len(lf.Matches), lf.Truncated)
	}
	next := testutil.Call[invMatches](t, cs, "log_read_file", map[string]any{"path": logPath, "max_matches": 2000, "offset": lf.NextOffset})
	if len(next.Matches) == 0 {
		t.Error("log_read_file: no continuation")
	}

	list := testutil.Call[invList](t, cs, "archive_list", map[string]any{"path": listZip})
	if !list.Truncated || list.NextOffset == 0 || list.TotalEntries != 400 || len(list.Entries) >= 400 {
		t.Errorf("archive_list: %d entries, truncated %v, total %d", len(list.Entries), list.Truncated, list.TotalEntries)
	}

	rd := testutil.Call[invRead](t, cs, "archive_read", map[string]any{"path": zipPath, "entry": "big.txt", "max_lines": 5000})
	if !rd.Truncated || len(rd.Content) > limit || rd.NextLineStart <= 1 || rd.LinesReturned == 0 {
		t.Errorf("archive_read: %d bytes, truncated %v, next %d", len(rd.Content), rd.Truncated, rd.NextLineStart)
	}

	df := testutil.Call[invDiff](t, cs, "fs_diff", map[string]any{"path_a": pa, "path_b": pb})
	if !df.Truncated || len(df.Diff) > limit {
		t.Errorf("fs_diff: %d bytes, truncated %v", len(df.Diff), df.Truncated)
	}
}
