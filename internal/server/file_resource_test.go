package server

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	"github.com/hondarer/backscratcher-mcp/internal/tools"
)

// connectLogged is connectWith that also returns the audit log path, with tweak applied to the configuration.
func connectLogged(t *testing.T, po policy.Options, tweak func(*config.Config)) (*mcp.ClientSession, string) {
	t.Helper()
	cfg := config.Default()
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	cfg.Policy = po
	if tweak != nil {
		tweak(&cfg)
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
	t.Cleanup(func() { closeServer(); al.Close() })
	return testutil.Connect(t, s, nil), cfg.LogFile
}

func readFileResource(cs *mcp.ClientSession, path string) (*mcp.ReadResourceResult, error) {
	return cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: tools.FileResourceURI(path)})
}

func writeFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFileResourceTemplateListed(t *testing.T) {
	list := func(cs *mcp.ClientSession) []string {
		var got []string
		for tpl, err := range cs.ResourceTemplates(context.Background(), nil) {
			if err != nil {
				t.Fatal(err)
			}
			got = append(got, tpl.URITemplate)
		}
		return got
	}
	if got := list(connect(t)); len(got) != 1 || got[0] != "backscratcher://file/{path}" {
		t.Errorf("templates = %v", got)
	}
	if got := list(connectWith(t, policy.Options{Tools: "all,-files"}, nil)); len(got) != 0 {
		t.Errorf("without the files group: %v", got)
	}
	// The help resources are unchanged.
	cs := connect(t)
	if res, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "backscratcher://help/files"}); err != nil || res.Contents[0].Text == "" {
		t.Errorf("help resource: %v", err)
	}
}

func TestFileResourceTextAndBlob(t *testing.T) {
	cs, log := connectLogged(t, policy.Options{}, nil)
	res, err := readFileResource(cs, writeFile(t, "a.json", []byte(`{"a": "日本語"}`)))
	if err != nil {
		t.Fatal(err)
	}
	if c := res.Contents[0]; c.Text != `{"a": "日本語"}` || c.MIMEType != "application/json" || len(c.Blob) != 0 {
		t.Errorf("text: %+v", c)
	}
	res, err = readFileResource(cs, writeFile(t, "plain.unknownext", []byte("hello\n")))
	if err != nil || res.Contents[0].MIMEType != "text/plain" || res.Contents[0].Text != "hello\n" {
		t.Errorf("default type: %+v %v", res, err)
	}
	bin := []byte{0, 1, 2, 0xff, 0xfe, 'x'}
	res, err = readFileResource(cs, writeFile(t, "b.bin", bin))
	if err != nil {
		t.Fatal(err)
	}
	if c := res.Contents[0]; string(c.Blob) != string(bin) || c.Text != "" || c.MIMEType != "application/octet-stream" {
		t.Errorf("blob: %+v", c)
	}
	// Each read is in the audit log with the URI as its argument.
	var found int
	for _, r := range testutil.ParseAuditLog(t, testutil.ReadAuditLog(t, log)) {
		if r["tool"] == "resources/read" {
			if args, _ := r["args"].(string); strings.HasPrefix(args, "backscratcher://file/") {
				found++
			}
		}
	}
	if found != 3 {
		t.Errorf("%d resources/read records, want 3", found)
	}
}

func TestFileResourceTruncated(t *testing.T) {
	cs, _ := connectLogged(t, policy.Options{}, func(c *config.Config) { c.MaxOutputBytes = 1024 })
	res, err := readFileResource(cs, writeFile(t, "big.txt", []byte(strings.Repeat("0123456789", 500))))
	if err != nil {
		t.Fatal(err)
	}
	c := res.Contents[0]
	if len(c.Text) == 0 || len(c.Text) >= 5000 || strings.Contains(c.Text, "truncated") {
		t.Errorf("text length %d", len(c.Text))
	}
	if c.Meta["truncated"] != true && res.Meta["truncated"] != true {
		t.Errorf("no truncated flag: %v %v len=%d", c.Meta, res.Meta, len(c.Text))
	}
}

func TestFileResourceErrors(t *testing.T) {
	cs := connect(t)
	dir := t.TempDir()
	if _, err := readFileResource(cs, dir); err == nil {
		t.Error("a directory was read")
	}
	_, err := readFileResource(cs, filepath.Join(dir, "missing"))
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "not found") {
		t.Errorf("missing file: %v", err)
	}
	if _, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "backscratcher://file/relative%2Fpath"}); err == nil {
		t.Error("a relative path was read")
	}
}

func TestFileResourcePolicy(t *testing.T) {
	allowed, denied := t.TempDir(), t.TempDir()
	in := writeFile(t, "ok.txt", []byte("ok"))
	if err := os.Rename(in, filepath.Join(allowed, "ok.txt")); err != nil {
		t.Fatal(err)
	}
	out := writeFile(t, "no.txt", []byte("no"))
	if err := os.Rename(out, filepath.Join(denied, "no.txt")); err != nil {
		t.Fatal(err)
	}
	cs, _ := connectLogged(t, policy.Options{AllowReadPaths: []string{allowed}}, nil)
	if res, err := readFileResource(cs, filepath.Join(allowed, "ok.txt")); err != nil || res.Contents[0].Text != "ok" {
		t.Errorf("allowed: %v", err)
	}
	if _, err := readFileResource(cs, filepath.Join(denied, "no.txt")); err == nil || !strings.Contains(err.Error(), "policy") {
		t.Errorf("denied: %v", err)
	}
	// A tool that asks for confirmation cannot be read as a resource.
	cs, _ = connectLogged(t, policy.Options{Confirm: "fs_read"}, nil)
	if _, err := readFileResource(cs, filepath.Join(allowed, "ok.txt")); err == nil || !strings.Contains(err.Error(), "confirmation") {
		t.Errorf("confirm: %v", err)
	}
}

func TestFileResourceRedaction(t *testing.T) {
	cs, log := connectLogged(t, policy.Options{RedactPatterns: []string{`SECRET-[0-9]+`}}, nil)
	res, err := readFileResource(cs, writeFile(t, "c.txt", []byte("key SECRET-12345 end")))
	if err != nil {
		t.Fatal(err)
	}
	if text := res.Contents[0].Text; strings.Contains(text, "SECRET-12345") || !strings.Contains(text, "[REDACTED]") {
		t.Errorf("text = %q", text)
	}
	// Bytes that cannot be masked are refused, as fs_read does for base64.
	if _, err := readFileResource(cs, writeFile(t, "d.bin", []byte("SECRET-12345\xff\x00"))); err == nil || strings.Contains(err.Error(), "SECRET-12345") {
		t.Errorf("blob with a secret: %v", err)
	}
	if strings.Contains(testutil.ReadAuditLog(t, log), "SECRET-12345") {
		t.Error("the secret is in the audit log")
	}
}
