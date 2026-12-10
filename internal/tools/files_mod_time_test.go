package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

func connectFileTools(t *testing.T) *mcp.ClientSession {
	t.Helper()
	logger, err := audit.Open("")
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted(), Audit: logger}
	srv := mcp.NewServer(&mcp.Implementation{Name: "backscratcher", Version: "test"}, nil)
	definitions(d, false).Register(srv)
	return testutil.Connect(t, srv, nil)
}

func TestFsWriteModTime(t *testing.T) {
	cs := connectFileTools(t)
	const zoned = "2026-11-01T09:00:00+09:00"
	const fractional = "2026-11-01T00:00:00.123456789Z"
	for _, tc := range []struct {
		name, mode, modTime string
		existing            bool
		offset              *int
		atomic              bool
		wantContent         string
	}{
		{name: "overwrite", mode: "overwrite", modTime: zoned, existing: true, wantContent: "new"},
		{name: "append", mode: "append", modTime: fractional, existing: true, wantContent: "originalnew"},
		{name: "offset", modTime: zoned, existing: true, offset: new(1), wantContent: "onewinal"},
		{name: "atomic", modTime: fractional, existing: true, atomic: true, wantContent: "new"},
		{name: "create", mode: "create", modTime: zoned, wantContent: "new"},
		{name: "create_at_offset", mode: "create", modTime: fractional, offset: new(1), wantContent: "\x00new"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "file.txt")
			if tc.existing {
				if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			args := map[string]any{"path": path, "content": "new", "mode": tc.mode, "atomic": tc.atomic, "mod_time": tc.modTime}
			if tc.offset != nil {
				args["offset"] = *tc.offset
			}
			testutil.Call[FsWriteOutput](t, cs, "fs_write", args)
			info, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			want, err := time.Parse(time.RFC3339Nano, tc.modTime)
			if err != nil {
				t.Fatal(err)
			}
			if info.ModTime().Sub(want).Abs() >= time.Second {
				t.Errorf("modification time = %v, want within one second of %v", info.ModTime(), want)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tc.wantContent {
				t.Errorf("content = %q, want %q", data, tc.wantContent)
			}
		})
	}
}

func TestFsWriteInvalidModTime(t *testing.T) {
	cs := connectFileTools(t)
	const useRFC3339 = "use RFC 3339, for example 2026-11-01T09:00:00Z"
	const outOfRange = "out of range: use a time between 1677-09-22 and 2262-04-11"
	for _, tc := range []struct{ name, value, reason string }{
		{"invalid", "yesterday", useRFC3339},
		{"empty", "", useRFC3339},
		{"below_range", "1677-09-21T23:59:59.999999999Z", outOfRange},
		{"above_range", "2262-04-11T00:00:00.000000001Z", outOfRange},
		{"zero_time", "0001-01-01T00:00:00Z", outOfRange},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			parent := filepath.Join(root, "missing")
			path := filepath.Join(parent, "file.txt")
			wantErr := fmt.Sprintf("invalid mod_time %q (%s)", tc.value, tc.reason)
			args := map[string]any{"path": path, "content": "replacement", "mod_time": tc.value, "make_dirs": true}
			if got := testutil.CallErr(t, cs, "fs_write", args); got != wantErr {
				t.Errorf("error = %q, want %q", got, wantErr)
			}
			if _, err := os.Stat(parent); !os.IsNotExist(err) {
				t.Errorf("parent directory check = %v, want not exist", err)
			}

			path = filepath.Join(root, "existing.txt")
			if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
				t.Fatal(err)
			}
			before, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			args["path"] = path
			if got := testutil.CallErr(t, cs, "fs_write", args); got != wantErr {
				t.Errorf("error for existing file = %q, want %q", got, wantErr)
			}
			after, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			if !after.ModTime().Equal(before.ModTime()) {
				t.Errorf("modification time changed from %v to %v", before.ModTime(), after.ModTime())
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != "original" {
				t.Errorf("content = %q, want original", data)
			}
		})
	}
}

func TestFsManifestModTime(t *testing.T) {
	cs := connectFileTools(t)
	root := t.TempDir()
	paths := []string{"first.txt", "sub/second.txt"}
	writeRelFiles(t, root, paths)
	base := time.Date(2026, time.November, 1, 9, 0, 0, 0, time.FixedZone("UTC+9", 9*60*60))
	for i, rel := range paths {
		path := filepath.Join(root, filepath.FromSlash(rel))
		stamp := base.Add(time.Duration(i) * (time.Hour + 123456789*time.Nanosecond))
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	out := testutil.Call[wire.FsManifestOutput](t, cs, "fs_manifest", map[string]any{"path": root})
	if len(out.Files) != len(paths) {
		t.Fatalf("manifest has %d files, want %d", len(out.Files), len(paths))
	}
	for _, entry := range out.Files {
		path := filepath.Join(root, filepath.FromSlash(entry.Path))
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := time.Parse(time.RFC3339Nano, entry.ModTime)
		if err != nil {
			t.Fatalf("%s: mod_time = %q: %v", entry.Path, entry.ModTime, err)
		}
		if got.Sub(info.ModTime()).Abs() >= time.Second {
			t.Errorf("%s: mod_time = %v, want within one second of %v", entry.Path, got, info.ModTime())
		}
		if want := info.ModTime().UTC().Format(time.RFC3339Nano); entry.ModTime != want {
			t.Errorf("%s: mod_time = %q, want %q", entry.Path, entry.ModTime, want)
		}
	}
}
