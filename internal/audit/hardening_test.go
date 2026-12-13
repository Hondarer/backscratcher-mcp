package audit

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func readFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCorrelationFields(t *testing.T) {
	base := filepath.Join(t.TempDir(), "audit.log")
	l, err := Open(base)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(l.SessionID()) {
		t.Fatalf("session id = %q, want 32 hex chars", l.SessionID())
	}
	id := l.NextCallID()
	l.Record(Call{ID: id, Name: "t (confirmation requested)", Args: map[string]string{"a": "b"}})
	l.Record(Call{ID: id, Name: "t", Args: map[string]string{"a": "b"}, Result: map[string]any{"exit_code": 0}})
	l.Tool("u", nil, 0, false, nil)
	l.Event("custom", "k", "v")
	recs := testutil.ParseAuditLog(t, testutil.ReadAuditLog(t, base))
	if len(recs) != 4 {
		t.Fatalf("%d records, want 4", len(recs))
	}
	for _, r := range recs {
		if r["session_id"] != l.SessionID() || r["pid"] != float64(os.Getpid()) {
			t.Errorf("record %v lacks session_id/pid", r)
		}
	}
	if recs[0]["call_id"] != recs[1]["call_id"] || recs[2]["call_id"] == recs[0]["call_id"] {
		t.Errorf("call ids = %v %v %v", recs[0]["call_id"], recs[1]["call_id"], recs[2]["call_id"])
	}
	if _, ok := recs[0]["result"]; ok {
		t.Error("empty result must not be recorded")
	}
	if res, _ := recs[1]["result"].(map[string]any); res["exit_code"] != float64(0) {
		t.Errorf("result = %v", recs[1]["result"])
	}
	other, _ := Open(filepath.Join(t.TempDir(), "x.log"))
	if other.SessionID() == l.SessionID() {
		t.Error("session ids must differ between loggers")
	}
}

func TestProcessAttrs(t *testing.T) {
	t.Setenv("SSH_CONNECTION", "10.0.0.1 5000 10.0.0.2 22")
	m := map[string]any{}
	attrs := ProcessAttrs()
	for i := 0; i+1 < len(attrs); i += 2 {
		m[attrs[i].(string)] = attrs[i+1]
	}
	if m["uid"] == nil || m["ssh_connection"] != "10.0.0.1 5000 10.0.0.2 22" {
		t.Errorf("attrs = %v", m)
	}
	t.Setenv("SSH_CONNECTION", "")
	for _, a := range ProcessAttrs() {
		if a == "ssh_connection" {
			t.Error("ssh_connection must be absent when unset")
		}
	}
}

type nested struct {
	Name  string            `json:"name"`
	Tags  []string          `json:"tags"`
	Attrs map[string]string `json:"attrs"`
	N     int               `json:"n"`
}

func TestMaskRecursive(t *testing.T) {
	base := filepath.Join(t.TempDir(), "audit.log")
	l, _ := Open(base)
	l.SetMask(func(s string) string { return strings.ReplaceAll(s, "SECRET", "[R]") })
	l.Record(Call{
		Name:   "t",
		Args:   nested{Name: "aSECRET", Tags: []string{"SECRET1"}, Attrs: map[string]string{"kSECRET": "vSECRET"}, N: 7},
		Err:    errors.New("failed SECRET"),
		Result: map[string]any{"x": []any{"SECRET"}},
	})
	l.Event("evSECRET", "s", "SECRET", "list", []string{"SECRET"}, "st", nested{Name: "SECRET"}, "err", errors.New("SECRET"), slog.String("a", "SECRET"))
	log := testutil.ReadAuditLog(t, base)
	if strings.Contains(log, "SECRET") {
		t.Fatalf("secret leaked: %s", log)
	}
	recs := testutil.ParseAuditLog(t, log)
	args := recs[0]["args"].(map[string]any)
	if args["n"] != float64(7) || args["name"] != "a[R]" {
		t.Errorf("args = %v", args)
	}
}

func TestMaskNotConfigured(t *testing.T) {
	base := filepath.Join(t.TempDir(), "audit.log")
	l, _ := Open(base)
	l.Event("e", "k", "plain")
	if !strings.Contains(testutil.ReadAuditLog(t, base), `"k":"plain"`) {
		t.Error("value changed without a mask")
	}
}

func TestSizeRotation(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "audit.log")
	now := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	l, err := open(base, 300, func() time.Time { return now }, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 60; i++ {
		l.Event("event", "pad", strings.Repeat("x", 40))
	}
	for gen := 0; gen <= 5; gen++ {
		name := "audit-2026-10-01.log"
		if gen > 0 {
			name = "audit-2026-10-01." + string(rune('0'+gen)) + ".log"
		}
		fi, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("generation %d missing: %v", gen, err)
		}
		if fi.Size() > 300 {
			t.Errorf("%s is %d bytes, over the limit", name, fi.Size())
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "audit-2026-10-01.6.log")); err == nil {
		t.Error("more than 5 generations kept")
	}
}

func TestNoLimitDoesNotRotate(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "audit.log")
	l, _ := open(base, 0, time.Now, io.Discard)
	for i := 0; i < 50; i++ {
		l.Event("event", "pad", strings.Repeat("x", 100))
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("%d files, want 1", len(entries))
	}
}

func TestPruneIncludesNumberedFiles(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "audit.log")
	for d := 1; d <= 9; d++ {
		day := time.Date(2026, 10, d, 0, 0, 0, 0, time.UTC).Format(dateLayout)
		for _, suffix := range []string{"", ".1", ".5"} {
			os.WriteFile(filepath.Join(dir, "audit-"+day+suffix+".log"), []byte("x\n"), 0o600)
		}
	}
	os.WriteFile(filepath.Join(dir, "audit-2026-10-01.6.log"), []byte("keep\n"), 0o600)
	now := time.Date(2026, 10, 10, 0, 0, 0, 0, time.UTC)
	l, _ := open(base, DefaultMaxBytes, func() time.Time { return now }, io.Discard)
	l.Event("e")
	if _, err := os.Stat(filepath.Join(dir, "audit-2026-10-09.1.log")); err != nil {
		t.Errorf("recent numbered file pruned: %v", err)
	}
	for _, name := range []string{"audit-2026-10-04.log", "audit-2026-10-04.1.log", "audit-2026-10-01.5.log"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("%s not pruned", name)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "audit-2026-10-01.6.log")); err != nil {
		t.Error("an unrelated file was removed")
	}
}

func TestWriteErrorWarningRateLimited(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "sub", "audit.log")
	var stderr bytes.Buffer
	now := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	l, err := open(base, 0, func() time.Time { return now }, &stderr)
	if err != nil {
		t.Fatal(err)
	}
	// Replace the log directory with a file so every write fails.
	if err := os.RemoveAll(filepath.Dir(base)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Dir(base), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		l.Event("lost") // must not panic or fail
	}
	if n := strings.Count(stderr.String(), "audit log write failed"); n != 1 {
		t.Fatalf("%d warnings, want 1: %q", n, stderr.String())
	}
	now = now.Add(2 * time.Minute)
	l.Event("lost")
	if n := strings.Count(stderr.String(), "audit log write failed"); n != 2 {
		t.Fatalf("%d warnings after the interval, want 2", n)
	}
}

func TestPrivateFilesAndDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits do not apply; the ACL is covered by internal/ownerdir tests")
	}
	dir := filepath.Join(t.TempDir(), "new", "logs")
	base := filepath.Join(dir, "audit.log")
	l, err := Open(base)
	if err != nil {
		t.Fatal(err)
	}
	l.Event("e")
	if fi, _ := os.Stat(dir); fi.Mode().Perm() != 0o700 {
		t.Errorf("directory mode = %v, want 0700", fi.Mode().Perm())
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if fi, _ := e.Info(); fi.Mode().Perm() != 0o600 {
			t.Errorf("%s mode = %v, want 0600", e.Name(), fi.Mode().Perm())
		}
	}
}

func TestExistingSharedDirectoryWarnsOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits do not apply")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	if _, err := open(filepath.Join(dir, "audit.log"), 0, time.Now, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr.String(), "not private") {
		t.Errorf("stderr = %q", stderr.String())
	}
}
