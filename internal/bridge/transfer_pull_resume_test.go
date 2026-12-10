package bridge

import (
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func pullFile(t *testing.T, ctx context.Context, tr *transfer, remote, local string, parallel int) (TransferOutput, error) {
	t.Helper()
	_, out, err := tr.pull(ctx, nil, TransferInput{LocalPath: local, RemotePath: remote, Parallel: parallel})
	return out, err
}

// wantReadsFrom checks that the reads of a pull started at off and went on from there.
func wantReadsFrom(t *testing.T, l *link, off int64) {
	t.Helper()
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.reads) == 0 || l.reads[0] != off || !slices.IsSorted(l.reads) {
		t.Errorf("read offsets %v, want them to start at %d", l.reads, off)
	}
}

// A pull whose connection is lost keeps the local partial file, and the same pull on the next
// connection reads only the rest of the file.
func TestPullResumesAfterDisconnect(t *testing.T) {
	remote, data := randomFile(t, t.TempDir(), "big.bin", 10*resumeChunk+123)
	local := filepath.Join(t.TempDir(), "big.bin")
	sourceTime := setFileModTime(t, remote, time.Unix(1600000000, 123456700))

	l, tr := newLink(t, onRead(4, func(l *link, _ context.Context, _ map[string]any) (mcp.Result, error) {
		l.ss.Close() // the target goes away, as when ssh ends
		return nil, nil
	}))
	out, err := pullFile(t, context.Background(), tr, remote, local, 1)
	if err != nil || out.Failed != 1 || out.Files[0].Result != "error" {
		t.Fatalf("interrupted pull: %+v, %v", out, err)
	}
	wantPart(t, local, data[:3*resumeChunk])

	l, tr = newLink(t, nil)
	out, err = pullFile(t, context.Background(), tr, remote, local, 1)
	if err != nil || out.Transferred != 1 || out.Files[0].Result != "sent" {
		t.Fatalf("resumed pull: %+v, %v", out, err)
	}
	if got := out.Files[0].ResumedBytes; got != 3*resumeChunk {
		t.Errorf("resumed_bytes = %d, want %d", got, 3*resumeChunk)
	}
	wantReadsFrom(t, l, 3*resumeChunk)
	wantContents(t, local, data)
	wantFileModTime(t, local, sourceTime)
}

// A cancelled pull keeps the local partial file, and the next pull continues it.
func TestPullResumesAfterCancel(t *testing.T) {
	remote, data := randomFile(t, t.TempDir(), "big.bin", 6*resumeChunk+7)
	local := filepath.Join(t.TempDir(), "big.bin")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, tr := newLink(t, onRead(3, func(_ *link, ctx context.Context, _ map[string]any) (mcp.Result, error) {
		cancel()
		return nil, ctx.Err()
	}))
	if _, err := pullFile(t, ctx, tr, remote, local, 1); err == nil {
		t.Fatal("the cancelled pull succeeded")
	}
	wantPart(t, local, data[:2*resumeChunk])

	l, tr := newLink(t, nil)
	out, err := pullFile(t, context.Background(), tr, remote, local, 1)
	if err != nil || out.Transferred != 1 || out.Files[0].ResumedBytes != 2*resumeChunk {
		t.Fatalf("resumed pull: %+v, %v", out, err)
	}
	wantReadsFrom(t, l, 2*resumeChunk)
	wantContents(t, local, data)
}

// When the remote file changes after an interrupted pull, the next pull continues the partial file,
// fails the verification and removes the partial file; the pull after it starts over.
func TestPullRemoteChangedAfterInterruption(t *testing.T) {
	remote, data := randomFile(t, t.TempDir(), "f.bin", 5*resumeChunk+3)
	local := filepath.Join(t.TempDir(), "f.bin")

	_, tr := newLink(t, onRead(3, func(l *link, _ context.Context, _ map[string]any) (mcp.Result, error) {
		l.ss.Close()
		return nil, nil
	}))
	if out, err := pullFile(t, context.Background(), tr, remote, local, 1); err != nil || out.Failed != 1 {
		t.Fatalf("interrupted pull: %+v, %v", out, err)
	}
	wantPart(t, local, data[:2*resumeChunk])

	changed := slices.Clone(data)
	rand.Read(changed[:resumeChunk]) // the start, which the partial file already holds
	if err := os.WriteFile(remote, changed, 0o644); err != nil {
		t.Fatal(err)
	}

	l, tr := newLink(t, nil)
	out, err := pullFile(t, context.Background(), tr, remote, local, 1)
	if err != nil || out.Failed != 1 || !strings.Contains(out.Files[0].Error, "verify") {
		t.Fatalf("pull of the changed file: %+v, %v", out, err)
	}
	wantReadsFrom(t, l, 2*resumeChunk)
	if _, err := os.Stat(local + partSuffix); !os.IsNotExist(err) {
		t.Errorf("the partial file is left: %v", err)
	}
	if _, err := os.Stat(local); !os.IsNotExist(err) {
		t.Errorf("the target file exists: %v", err)
	}

	l, tr = newLink(t, nil)
	out, err = pullFile(t, context.Background(), tr, remote, local, 1)
	if err != nil || out.Transferred != 1 || out.Files[0].ResumedBytes != 0 {
		t.Fatalf("pull after the failed one: %+v, %v", out, err)
	}
	wantReadsFrom(t, l, 0)
	wantContents(t, local, changed)
}

// A partial file that is empty or larger than the remote file is replaced and the file is read from
// the start. A partial file that already holds the whole file is not read again.
func TestPullPartialFileCases(t *testing.T) {
	remote, data := randomFile(t, t.TempDir(), "f.bin", 4*resumeChunk+5)
	for _, tc := range []struct {
		name    string
		part    []byte
		resumed int64
	}{
		{name: "larger", part: append(slices.Clone(data), 'x')},
		{name: "empty", part: []byte{}},
		{name: "complete", part: data, resumed: int64(len(data))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			local := filepath.Join(t.TempDir(), "f.bin")
			if err := os.WriteFile(local+partSuffix, tc.part, 0o644); err != nil {
				t.Fatal(err)
			}
			l, tr := newLink(t, nil)
			out, err := pullFile(t, context.Background(), tr, remote, local, 1)
			if err != nil || out.Transferred != 1 || out.Files[0].Result != "sent" {
				t.Fatalf("pull: %+v, %v", out, err)
			}
			if got := out.Files[0].ResumedBytes; got != tc.resumed {
				t.Errorf("resumed_bytes = %d, want %d", got, tc.resumed)
			}
			if tc.resumed == int64(len(data)) {
				if n := l.count("fs_read"); n != 0 {
					t.Errorf("fs_read calls = %d, want 0", n)
				}
			} else {
				wantReadsFrom(t, l, 0)
			}
			wantContents(t, local, data)
		})
	}
}

// A read that the target refuses removes the partial file, as other errors do.
func TestPullRemovesPartOnReadError(t *testing.T) {
	remote, _ := randomFile(t, t.TempDir(), "f.bin", 4*resumeChunk)
	local := filepath.Join(t.TempDir(), "f.bin")
	_, tr := newLink(t, onRead(3, func(_ *link, _ context.Context, args map[string]any) (mcp.Result, error) {
		args["path"] = args["path"].(string) + ".missing" // the target cannot read it
		return nil, nil
	}))
	out, err := pullFile(t, context.Background(), tr, remote, local, 1)
	if err != nil || out.Failed != 1 || !strings.Contains(out.Files[0].Error, "fs_read") {
		t.Fatalf("pull: %+v, %v", out, err)
	}
	if _, err := os.Stat(local + partSuffix); !os.IsNotExist(err) {
		t.Errorf("the partial file is left: %v", err)
	}
}

// With parallel transfers of a directory, only the file that has a partial file continues it.
func TestPullResumesOneOfParallelFiles(t *testing.T) {
	src := t.TempDir()
	files := map[string][]byte{}
	for _, name := range []string{"a.bin", "b.bin", "c.bin"} {
		_, files[name] = randomFile(t, src, name, 3*resumeChunk+11)
	}
	dest := t.TempDir()
	part := files["b.bin"][:2*resumeChunk]
	if err := os.WriteFile(filepath.Join(dest, "b.bin"+partSuffix), part, 0o644); err != nil {
		t.Fatal(err)
	}
	l, tr := newLink(t, nil)
	out, err := pullFile(t, context.Background(), tr, src, dest, 2)
	if err != nil || out.Transferred != 3 || out.Failed != 0 {
		t.Fatalf("pull: %+v, %v", out, err)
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
	for name, data := range files {
		wantContents(t, filepath.Join(dest, name), data)
	}
	// Only a.bin and c.bin are read from the start.
	l.mu.Lock()
	defer l.mu.Unlock()
	if n := len(slices.DeleteFunc(slices.Clone(l.reads), func(off int64) bool { return off != 0 })); n != 2 {
		t.Errorf("reads from offset 0 = %d, want 2 (offsets %v)", n, l.reads)
	}
}
