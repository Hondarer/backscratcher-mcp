package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// Masking applies to text. A base64 read would carry a secret past it, so a chunk that matches a
// redaction pattern is refused; text reads are masked as before.
func TestRedactionAppliesToBase64Reads(t *testing.T) {
	dir := t.TempDir()
	secret := filepath.Join(dir, "secret.txt")
	plain := filepath.Join(dir, "plain.txt")
	if err := os.WriteFile(secret, []byte("user=a\ntoken SECRET-12345\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(plain, []byte("nothing to hide\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cs := connectWith(t, policy.Options{Redact: true, RedactPatterns: []string{`SECRET-[0-9]+`}}, nil)

	msg := testutil.CallErr(t, cs, "fs_read", map[string]any{"path": secret, "content_encoding": "base64"})
	if !strings.Contains(msg, "redaction pattern") {
		t.Errorf("base64 read of a secret: %q", msg)
	}
	// Reading in pieces does not help when a piece holds the whole pattern.
	msg = testutil.CallErr(t, cs, "fs_read", map[string]any{"path": secret, "content_encoding": "base64", "offset": 7, "max_bytes": 100})
	if !strings.Contains(msg, "redaction pattern") {
		t.Errorf("ranged base64 read of a secret: %q", msg)
	}

	type readOut struct {
		Content string `json:"content"`
	}
	if got := testutil.Call[readOut](t, cs, "fs_read", map[string]any{"path": secret}); strings.Contains(got.Content, "SECRET-12345") {
		t.Errorf("text read exposes the secret: %q", got.Content)
	}
	if got := testutil.Call[readOut](t, cs, "fs_read", map[string]any{"path": plain, "content_encoding": "base64"}); got.Content == "" {
		t.Error("base64 read of a file without secrets returned nothing")
	}

	// Without --redact, base64 reads are unchanged.
	open := connectWith(t, policy.Options{}, nil)
	if got := testutil.Call[readOut](t, open, "fs_read", map[string]any{"path": secret, "content_encoding": "base64"}); got.Content == "" {
		t.Error("base64 read without redaction returned nothing")
	}
}
