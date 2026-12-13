package bridge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

// A partial file that already holds the whole file is not sent again, and the file still gets the
// modification time of the source.
func TestPushCompletePartialFileModTime(t *testing.T) {
	local, data := randomFile(t, t.TempDir(), "file", 64<<10)
	sourceTime := setFileModTime(t, local, time.Unix(1600000000, 123456700))
	for _, tc := range []struct {
		name     string
		partTime time.Time
	}{
		{"different time", sourceTime.Add(-time.Hour)},
		{"same time", sourceTime},
	} {
		t.Run(tc.name, func(t *testing.T) {
			remote := filepath.Join(t.TempDir(), "file")
			part := remote + partSuffix
			if err := os.WriteFile(part, data, 0o644); err != nil {
				t.Fatal(err)
			}
			setFileModTime(t, part, tc.partTime)
			l, tr := newLink(t, nil)
			out, err := pushFile(t, t.Context(), tr, local, remote, 1)
			if err != nil || out.Transferred != 1 || out.Files[0].ResumedBytes != int64(len(data)) {
				t.Fatalf("push: %+v, %v", out, err)
			}
			if l.sent != 0 {
				t.Errorf("sent %d bytes of a complete partial file", l.sent)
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
			_, tr := newLink(t, fakeTarget([]string{"file"}, "replacement", modTime))
			_, out, err := tr.pull(t.Context(), nil, TransferInput{LocalPath: dest, RemotePath: "/remote", Overwrite: true})
			if err != nil || out.Failed != 1 || out.Files[0].Result != "error" || !strings.Contains(out.Files[0].Error, "mod_time") {
				t.Fatalf("pull: %+v, %v", out, err)
			}
			wantContents(t, path, []byte("original"))
			wantFileModTime(t, path, originalTime)
		})
	}
}
