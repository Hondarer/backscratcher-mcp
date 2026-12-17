package bridge

import (
	"bytes"
	"context"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/config"
)

// logBuffer collects what the bridge writes with the log package (standard error).
type logBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *logBuffer) lines() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []string
	for _, ln := range strings.Split(l.b.String(), "\n") {
		if strings.Contains(ln, "channel compression") {
			out = append(out, ln)
		}
	}
	return out
}

func captureLog(t *testing.T) *logBuffer {
	t.Helper()
	buf := new(logBuffer)
	log.SetOutput(buf)
	flags := log.Flags()
	log.SetFlags(0)
	t.Cleanup(func() { log.SetOutput(os.Stderr); log.SetFlags(flags) })
	return buf
}

func TestCompressFlag(t *testing.T) {
	parse := func(args ...string) (Options, error) {
		fs := cmdline.NewFlags("backscratcher bridge", usage)
		var opt Options
		opt.AddFlags(fs.FlagSet)
		if _, code, ok := fs.Parse(append(args, "--", "ssh", "target"), cmdline.IO{Stdout: io.Discard, Stderr: io.Discard}); !ok {
			t.Fatalf("parse %v: exit %d", args, code)
		}
		return opt, opt.CheckCompress()
	}
	for _, tc := range []struct {
		args  []string
		level string
	}{
		{nil, "default"}, {[]string{"--compress", "off"}, ""}, {[]string{"--compress", "fastest"}, "fastest"},
		{[]string{"--compress=better"}, "better"}, {[]string{"--compress", "default"}, "default"},
	} {
		opt, err := parse(tc.args...)
		if err != nil || opt.compressLevel() != tc.level {
			t.Errorf("%v: level %q, %v", tc.args, opt.compressLevel(), err)
		}
	}
	// Given twice, the last wins: a profile's option comes before the command line's.
	if opt, _ := parse("--compress", "off", "--compress", "better"); opt.compressLevel() != "better" {
		t.Errorf("last value: %q", opt.compressLevel())
	}
	if _, err := parse("--compress", "max"); err == nil || err.Error() != "--compress must be off, fastest, default or better" {
		t.Errorf("unknown value: %v", err)
	}
	if err := (&Options{Compress: "max"}).CheckCompress(); err == nil {
		t.Error("Options.Compress max accepted")
	}
	if _, err := Open(context.Background(), Options{Compress: "max"}, nil, Local{}); err == nil || !strings.Contains(err.Error(), "--compress must be") {
		t.Errorf("Open: %v", err)
	}
}

func TestCompressionLogAndStatus(t *testing.T) {
	for _, tc := range []struct {
		name     string
		opt      Options
		noTarget bool
		line     string
		method   string
	}{
		{"default", Options{Compress: "default"}, false, "backscratcher: channel compression: zstd (level default)", "zstd"},
		{"better", Options{Compress: "better"}, false, "backscratcher: channel compression: zstd (level better)", "zstd"},
		{"off", Options{Compress: "off"}, false, "backscratcher: channel compression: off (--compress off)", "none"},
		{"refused", Options{Compress: "fastest"}, true, "backscratcher: channel compression: off (the target refuses compression (--no-compress))", "none"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buf := captureLog(t)
			f := newCutTarget(t)
			if tc.noTarget {
				f.tweak = func(_ int, cfg *config.Config) { cfg.NoCompress = true }
			}
			_, r := startRelay(t, f, tc.opt, Local{}, nil)
			if got := buf.lines(); len(got) != 1 || got[0] != tc.line {
				t.Fatalf("lines %q, want %q", got, tc.line)
			}
			st, ok := r.Compression()
			if !ok || st.Method != tc.method || st.SentBytes == 0 || st.ReceivedBytes == 0 {
				t.Fatalf("%+v %v", st, ok)
			}
			if tc.method == "none" && (st.SentWireBytes != st.SentBytes || st.Reason == "") {
				t.Errorf("none: %+v", st)
			}
			if tc.method == "zstd" && (st.Level != tc.opt.Compress || st.Reason != "") {
				t.Errorf("zstd: %+v", st)
			}
		})
	}
}

// After a reconnect the bridge logs the new negotiation and the totals continue.
func TestCompressionAfterReconnect(t *testing.T) {
	fastReconnect(t)
	buf := captureLog(t)
	f := newCutTarget(t)
	cs, r := startRelay(t, f, Options{Compress: "default", Reconnect: true, ReconnectTimeout: time.Minute}, Local{}, nil)
	// Text that compresses: a file of repeated lines read through fs_read.
	p := filepath.Join(t.TempDir(), "log.txt")
	if err := os.WriteFile(p, bytes.Repeat([]byte("2026-12-17 INFO request handled in 3ms\n"), 2000), 0o644); err != nil {
		t.Fatal(err)
	}
	read := func() error {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "fs_read", Arguments: map[string]any{"path": p}})
		if err == nil && res.IsError {
			err = io.ErrUnexpectedEOF
		}
		return err
	}
	if err := read(); err != nil {
		t.Fatal(err)
	}
	before, _ := r.Compression()
	if before.ReceivedBytes < 70000 || before.ReceivedWireBytes >= before.ReceivedBytes/2 {
		t.Fatalf("before: %+v", before)
	}
	f.cut()
	waitUntil(t, "a second negotiation", func() bool { return len(buf.lines()) == 2 })
	waitUntil(t, "calls work again", func() bool { return read() == nil })
	after, _ := r.Compression()
	if after.Method != "zstd" || after.ReceivedBytes <= before.ReceivedBytes || after.SentBytes <= before.SentBytes {
		t.Errorf("after: %+v, before: %+v", after, before)
	}
}
