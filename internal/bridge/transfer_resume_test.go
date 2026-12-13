package bridge

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	xfer "github.com/hondarer/backscratcher-mcp/internal/transfer"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// A push whose connection is lost keeps the partial file, and the same push on the next connection
// sends only the rest of the file.
func TestPushResumesAfterDisconnect(t *testing.T) {
	local, data := randomFile(t, t.TempDir(), "big.bin", 10*resumeChunk+123)
	remote := filepath.Join(t.TempDir(), "big.bin")
	sourceTime := setFileModTime(t, local, time.Unix(1600000000, 123456700))

	l, tr := newLink(t, nil)
	l.cutSent = 4 // the target goes away, as when ssh ends
	out, err := pushFile(t, context.Background(), tr, local, remote, 1)
	if err != nil || out.Failed != 1 || out.Files[0].Result != "error" {
		t.Fatalf("interrupted push: %+v, %v", out, err)
	}
	l.wait()
	if l.count("fs_remove") != 0 {
		t.Error("the interrupted push asked to remove the partial file")
	}
	wantPart(t, remote, data[:3*resumeChunk])

	l, tr = newLink(t, nil)
	out, err = pushFile(t, context.Background(), tr, local, remote, 1)
	if err != nil || out.Transferred != 1 || out.Files[0].Result != "sent" {
		t.Fatalf("resumed push: %+v, %v", out, err)
	}
	if got := out.Files[0].ResumedBytes; got != 3*resumeChunk {
		t.Errorf("resumed_bytes = %d, want %d", got, 3*resumeChunk)
	}
	if want := int64(len(data) - 3*resumeChunk); l.sent != want {
		t.Errorf("sent %d bytes, want %d of %d", l.sent, want, len(data))
	}
	wantContents(t, remote, data)
	wantFileModTime(t, remote, sourceTime)
}

// A cancelled push keeps the partial file, and the next push continues it.
func TestPushResumesAfterCancel(t *testing.T) {
	local, data := randomFile(t, t.TempDir(), "big.bin", 6*resumeChunk+7)
	remote := filepath.Join(t.TempDir(), "big.bin")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	l, tr := newLink(t, nil)
	l.onSent = func(n int) {
		if n == 2 {
			cancel()
		}
	}
	if _, err := pushFile(t, ctx, tr, local, remote, 1); err == nil {
		t.Fatal("the cancelled push succeeded")
	}
	l.wait()
	if l.count("fs_remove") != 0 {
		t.Error("the cancelled push asked to remove the partial file")
	}
	part, err := os.ReadFile(remote + partSuffix)
	if err != nil || len(part) < 2*resumeChunk || len(part)%resumeChunk != 0 || len(part) >= len(data) || string(part) != string(data[:len(part)]) {
		t.Fatalf("partial file: %d bytes, %v", len(part), err)
	}

	l, tr = newLink(t, nil)
	out, err := pushFile(t, context.Background(), tr, local, remote, 1)
	if err != nil || out.Transferred != 1 || out.Files[0].ResumedBytes != int64(len(part)) {
		t.Fatalf("resumed push: %+v, %v", out, err)
	}
	if want := int64(len(data) - len(part)); l.sent != want {
		t.Errorf("sent %d bytes, want %d", l.sent, want)
	}
	wantContents(t, remote, data)
}

// A partial file that cannot be continued is replaced: its start differs from the local file (the
// local file changed), it is larger than the local file, or it cannot be checked. A partial file
// that already holds the whole file is not sent again.
func TestPushPartialFileCases(t *testing.T) {
	local, data := randomFile(t, t.TempDir(), "f.bin", 4*resumeChunk+5)
	other := make([]byte, 2*resumeChunk)
	rand.Read(other)
	for _, tc := range []struct {
		name    string
		part    []byte
		deny    bool // the target refuses the check of the partial file
		resumed int64
	}{
		{name: "start differs", part: other},
		{name: "larger", part: append(slices.Clone(data), 'x')},
		{name: "empty", part: []byte{}},
		{name: "check fails", part: data[:resumeChunk], deny: true},
		{name: "complete", part: data, resumed: int64(len(data))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			remote := filepath.Join(t.TempDir(), "f.bin")
			if err := os.WriteFile(remote+partSuffix, tc.part, 0o644); err != nil {
				t.Fatal(err)
			}
			var hook func(*link, string, *xfer.Request) *answer
			if tc.deny {
				var once sync.Once
				hook = func(_ *link, name string, req *xfer.Request) *answer {
					var ans *answer
					if name == "fs_manifest" && strings.HasSuffix(req.Path, partSuffix) {
						once.Do(func() { ans = &answer{err: "policy: denied"} })
					}
					return ans
				}
			}
			l, tr := newLink(t, hook)
			out, err := pushFile(t, context.Background(), tr, local, remote, 1)
			if err != nil || out.Transferred != 1 || out.Files[0].Result != "sent" {
				t.Fatalf("push: %+v, %v", out, err)
			}
			if got := out.Files[0].ResumedBytes; got != tc.resumed {
				t.Errorf("resumed_bytes = %d, want %d", got, tc.resumed)
			}
			if want := int64(len(data)) - tc.resumed; l.sent != want {
				t.Errorf("sent %d bytes, want %d", l.sent, want)
			}
			wantContents(t, remote, data)
		})
	}
}

// A partial file that the sender believes to be the start of the file, but whose contents differ on
// the target, is refused by the target's own comparison before anything is written to it, and the
// partial file is removed.
func TestPushTargetRefusesMismatchedPrefix(t *testing.T) {
	local, data := randomFile(t, t.TempDir(), "f.bin", 3*resumeChunk)
	remote := filepath.Join(t.TempDir(), "f.bin")
	other := make([]byte, resumeChunk)
	rand.Read(other)
	if err := os.WriteFile(remote+partSuffix, other, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data[:resumeChunk])
	l, tr := newLink(t, func(_ *link, name string, req *xfer.Request) *answer {
		if name == "fs_manifest" && strings.HasSuffix(req.Path, partSuffix) {
			// The check of the partial file is told that it matches the local file's start.
			return &answer{manifest: &wire.FsManifestOutput{Files: []wire.ManifestEntry{{Path: "f.bin" + partSuffix, Size: resumeChunk, SHA256: hex.EncodeToString(sum[:])}}}}
		}
		return nil
	})
	out, err := pushFile(t, context.Background(), tr, local, remote, 1)
	if err != nil || out.Failed != 1 || !strings.Contains(out.Files[0].Error, "differs") {
		t.Fatalf("push: %+v, %v", out, err)
	}
	if l.sent != 0 {
		t.Errorf("sent %d bytes to a partial file that does not match", l.sent)
	}
}

// A push that the target refuses before it starts removes a partial file, as other errors do.
func TestPushRemovesPartOnRefusal(t *testing.T) {
	local, _ := randomFile(t, t.TempDir(), "f.bin", 4*resumeChunk)
	remote := filepath.Join(t.TempDir(), "f.bin")
	l, tr := newLink(t, func(_ *link, name string, req *xfer.Request) *answer {
		if name == "fs_write" {
			req.ModTime = "not a time" // the target refuses the request
		}
		return nil
	})
	out, err := pushFile(t, context.Background(), tr, local, remote, 1)
	if err != nil || out.Failed != 1 || !strings.Contains(out.Files[0].Error, "mod_time") {
		t.Fatalf("push: %+v, %v", out, err)
	}
	l.wait()
	if l.count("fs_remove") != 1 {
		t.Error("the partial file was not removed")
	}
	if _, err := os.Stat(remote + partSuffix); !os.IsNotExist(err) {
		t.Errorf("the partial file is left: %v", err)
	}
}

// A copy that does not have the SHA-256 the sender announced is not put in place, and its partial
// file is removed by the target.
func TestPushVerificationFailureRemovesPart(t *testing.T) {
	local, _ := randomFile(t, t.TempDir(), "f.bin", 2*resumeChunk+3)
	remote := filepath.Join(t.TempDir(), "f.bin")
	l, tr := newLink(t, func(_ *link, name string, req *xfer.Request) *answer {
		if name == "fs_write" {
			req.SHA256 = strings.Repeat("0", 64) // as if the local file changed while sending
		}
		return nil
	})
	out, err := pushFile(t, context.Background(), tr, local, remote, 1)
	if err != nil || out.Failed != 1 || !strings.Contains(out.Files[0].Error, "verify") {
		t.Fatalf("push: %+v, %v", out, err)
	}
	l.wait()
	for _, p := range []string{remote, remote + partSuffix} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s is left: %v", p, err)
		}
	}
}

// With parallel transfers of a directory, only the file that has a partial file continues it. The
// directory's manifest lists the partial files, so no file needs a check of its own.
func TestPushResumesOneOfParallelFiles(t *testing.T) {
	src := t.TempDir()
	files := map[string][]byte{}
	for _, name := range []string{"a.bin", "b.bin", "c.bin"} {
		_, files[name] = randomFile(t, src, name, 3*resumeChunk+11)
	}
	remote := t.TempDir()
	part := files["b.bin"][:2*resumeChunk]
	if err := os.WriteFile(filepath.Join(remote, "b.bin"+partSuffix), part, 0o644); err != nil {
		t.Fatal(err)
	}
	l, tr := newLink(t, nil)
	out, err := pushFile(t, context.Background(), tr, src, remote, 2)
	if err != nil || out.Transferred != 3 || out.Failed != 0 {
		t.Fatalf("push: %+v, %v", out, err)
	}
	for _, r := range out.Files {
		want := int64(0)
		if r.Path == "b.bin" {
			want = int64(len(part))
		}
		if r.ResumedBytes != want {
			t.Errorf("%s: resumed_bytes = %d, want %d", r.Path, r.ResumedBytes, want)
		}
	}
	var total int64
	for name, data := range files {
		total += int64(len(data))
		wantContents(t, filepath.Join(remote, name), data)
	}
	if want := total - int64(len(part)); l.sent != want {
		t.Errorf("sent %d bytes, want %d", l.sent, want)
	}
	// One manifest of the directory: the verification happens in the stream of each file.
	if got := l.count("fs_manifest"); got != 1 {
		t.Errorf("manifest operations = %d, want 1", got)
	}
}

// Without a partial file, a push makes one stream per file, plus one check of the partial file for
// a single file.
func TestPushCallsWithoutPartialFile(t *testing.T) {
	local, _ := randomFile(t, t.TempDir(), "f.bin", 2*resumeChunk+1)
	remote := filepath.Join(t.TempDir(), "f.bin")
	sourceTime := setFileModTime(t, local, time.Unix(1600000000, 123456700))
	l, tr := newLink(t, func(_ *link, name string, req *xfer.Request) *answer {
		if name == "fs_write" && req.ModTime != sourceTime.UTC().Format(time.RFC3339Nano) {
			t.Errorf("push mod_time = %v, want %v", req.ModTime, sourceTime)
		}
		return nil
	})
	if out, err := pushFile(t, context.Background(), tr, local, remote, 1); err != nil || out.Transferred != 1 || out.Files[0].ResumedBytes != 0 {
		t.Fatalf("push: %+v, %v", out, err)
	}
	want := []string{
		"fs_stat", "fs_stat", "fs_stat", // destination, then free space of the destination and its parent
		"fs_manifest", // the check of the partial file
		"fs_write",    // the whole file in one stream
	}
	if !slices.Equal(l.calls, want) {
		t.Errorf("calls:\n%v\nwant\n%v", l.calls, want)
	}
}
