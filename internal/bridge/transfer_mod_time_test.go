package bridge

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func setFileModTime(t *testing.T, path string, timestamp time.Time) time.Time {
	t.Helper()
	if err := os.Chtimes(path, timestamp, timestamp); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fi.ModTime()
}

func wantFileModTime(t *testing.T, path string, want time.Time) {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.ModTime().Sub(want).Abs() >= time.Second {
		t.Errorf("%s: mod_time = %s, want %s (within one second)", path, fi.ModTime(), want)
	}
}

func TestPushCompletePartialFileModTime(t *testing.T) {
	local, data := randomFile(t, t.TempDir(), "file", 64<<10)
	sourceTime := setFileModTime(t, local, time.Unix(1600000000, 123456700))
	for _, tc := range []struct {
		name     string
		partTime time.Time
		writes   int
	}{
		{"different time", sourceTime.Add(-time.Hour), 1},
		{"same time", sourceTime, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			remote := filepath.Join(t.TempDir(), "file")
			part := remote + partSuffix
			if err := os.WriteFile(part, data, 0o644); err != nil {
				t.Fatal(err)
			}
			setFileModTime(t, part, tc.partTime)
			l, tr := newLink(t, onWrite(1, func(_ *link, _ context.Context, args map[string]any) (mcp.Result, error) {
				if args["path"] != part || args["offset"] != int64(len(data)) || args["content"] != "" || args["mod_time"] != sourceTime.UTC().Format(time.RFC3339Nano) {
					t.Errorf("unexpected write to complete partial file: path=%v offset=%v mod_time=%v content empty=%t", args["path"], args["offset"], args["mod_time"], args["content"] == "")
				}
				return nil, nil
			}))
			out, err := pushFile(t, t.Context(), tr, local, remote, 1)
			if err != nil || out.Transferred != 1 || out.Files[0].ResumedBytes != int64(len(data)) {
				t.Fatalf("push: %+v, %v", out, err)
			}
			if l.writes != tc.writes || l.sent != 0 {
				t.Errorf("got %d writes and %d content bytes, want %d writes and 0 bytes", l.writes, l.sent, tc.writes)
			}
			if i := slices.Index(l.calls, "fs_write"); i >= 0 && !slices.Equal(l.calls[i+1:], []string{"fs_manifest", "fs_move"}) {
				t.Errorf("calls after fs_write: %v", l.calls[i+1:])
			}
			wantContents(t, remote, data)
			wantFileModTime(t, remote, sourceTime)
		})
	}
}

func TestPullInvalidManifestModTime(t *testing.T) {
	for _, modTime := range []string{"", "invalid"} {
		t.Run("mod_time="+modTime, func(t *testing.T) {
			dest := t.TempDir()
			path := filepath.Join(dest, "file")
			if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
				t.Fatal(err)
			}
			originalTime := setFileModTime(t, path, time.Unix(1600000000, 0))
			tr := &transfer{remote: fakeRemote(t, []string{"file"}, "replacement", modTime), local: policy.Unrestricted(), chunk: resumeChunk}
			_, out, err := tr.pull(t.Context(), nil, TransferInput{LocalPath: dest, RemotePath: "/remote", Overwrite: true})
			if err != nil || out.Failed != 1 || out.Files[0].Result != "error" || !strings.Contains(out.Files[0].Error, "mod_time") {
				t.Fatalf("pull: %+v, %v", out, err)
			}
			wantContents(t, path, []byte("original"))
			wantFileModTime(t, path, originalTime)
		})
	}
}
