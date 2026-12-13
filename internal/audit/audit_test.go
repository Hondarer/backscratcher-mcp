package audit

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestReadAuditLogAcrossMidnight(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "audit.log")
	now := time.Date(2026, 10, 1, 23, 59, 59, 0, time.UTC)
	l, err := open(base, DefaultMaxBytes, func() time.Time { return now }, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	// The writability check leaves an empty file when the first event is after midnight.
	now = now.Add(time.Second)
	l.Event("first")
	now = now.AddDate(0, 0, 1)
	l.Event("second")
	for _, name := range []string{"audit.log", "audit-notes.log", "audit-other-2026-10-02.log", "audit-2026-10-02.log.bak"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("unrelated\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	records := testutil.ParseAuditLog(t, testutil.ReadAuditLog(t, base))
	if len(records) != 2 || records[0]["msg"] != "first" || records[1]["msg"] != "second" {
		t.Fatalf("audit records = %v, want first and second", records)
	}
}

func TestDailyFilesAndPruning(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "audit.log")
	day := time.Date(2026, 10, 1, 12, 0, 0, 0, time.Local)
	clock := func() time.Time { return day }
	other := filepath.Join(dir, "audit-notes.log") // non-dated filename
	os.WriteFile(other, []byte("keep"), 0o600)
	os.WriteFile(filepath.Join(dir, "audit.log"), []byte("old"), 0o600) // undated file

	l, err := open(base, DefaultMaxBytes, clock, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8; i++ {
		l.Event("tick", "i", i)
		day = day.AddDate(0, 0, 1)
	}
	l.Event("last")

	var names []string
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		names = append(names, e.Name())
	}
	want := []string{
		"audit-2026-10-04.log", "audit-2026-10-05.log", "audit-2026-10-06.log", "audit-2026-10-07.log",
		"audit-2026-10-08.log", "audit-2026-10-09.log", "audit-notes.log", "audit.log",
	}
	if !slices.Equal(names, want) {
		t.Fatalf("files = %v, want %v", names, want)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "audit-2026-10-09.log")); len(testutil.ParseAuditLog(t, string(b))) != 1 {
		t.Errorf("today's file = %q", b)
	}
}

func TestConcurrentWriters(t *testing.T) {
	base := filepath.Join(t.TempDir(), "audit.log")
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		l, err := Open(base)
		if err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 250; i++ {
				l.Tool("exec_run", map[string]any{"command": "echo hello", "i": i}, time.Millisecond, false, nil)
			}
		}()
	}
	wg.Wait()
	total := len(testutil.ParseAuditLog(t, testutil.ReadAuditLog(t, base)))
	if total != 1000 {
		t.Errorf("%d records, want 1000", total)
	}
}

func TestSessionSecretMask(t *testing.T) {
	base := filepath.Join(t.TempDir(), "audit.log")
	l, err := Open(base)
	if err != nil {
		t.Fatal(err)
	}
	secret := "session-secret-value"
	l.SetMask(func(s string) string { return strings.ReplaceAll(s, secret, "[REDACTED]") })
	l.Tool("test", map[string]string{"proxy": secret}, 0, false, errors.New(secret))
	l.Event("server_stop", "error", secret)
	log := testutil.ReadAuditLog(t, base)
	if strings.Contains(log, secret) || !strings.Contains(log, "[REDACTED]") {
		t.Fatalf("secret mask failed")
	}
	if n := len(testutil.ParseAuditLog(t, log)); n != 2 {
		t.Fatalf("%d audit records, want 2", n)
	}
}
