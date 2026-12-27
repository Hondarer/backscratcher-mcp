package transfer

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/diskfree"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestMain(m *testing.M) { testutil.Main(m) }

// known maps the tools that transfers stand for to their group, as the policy needs.
var known = map[string]string{
	"fs_manifest": "files", "fs_read": "files", "fs_stat": "files",
	"fs_write": "files", "fs_mkdir": "files", "fs_symlink": "files", "fs_remove": "files",
}

// pipeDialer serves each stream with a Target over an in-memory pipe, as the channel would.
type pipeDialer struct {
	target *Target
	ctx    context.Context
	wrap   func(net.Conn) net.Conn // wraps the client side of a stream
	wg     sync.WaitGroup
}

func (d *pipeDialer) Dial(context.Context, string, string, int, uint64) (net.Conn, error) {
	c, s := net.Pipe()
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		defer s.Close()
		d.target.Serve(d.ctx, s)
	}()
	if d.wrap != nil {
		return d.wrap(c), nil
	}
	return c, nil
}

// connect returns a client whose target applies the policy.
func connect(t *testing.T, opt policy.Options) (*Client, *pipeDialer) {
	t.Helper()
	pol, err := policy.New(opt, known)
	if err != nil {
		t.Fatal(err)
	}
	return connectWith(t, TargetOptions{Policy: pol})
}

func connectWith(t *testing.T, opt TargetOptions) (*Client, *pipeDialer) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	d := &pipeDialer{target: NewTarget(opt), ctx: ctx}
	return NewClient(d), d
}

// cutAfter closes a stream once more than n bytes were written to it, as a lost connection does.
type cutAfter struct {
	net.Conn
	left int
}

func (c *cutAfter) Write(p []byte) (int, error) {
	if c.left < 0 {
		return 0, io.ErrClosedPipe
	}
	if len(p) > c.left {
		c.left = -1
		c.Conn.Close()
		return 0, io.ErrClosedPipe
	}
	c.left -= len(p)
	return c.Conn.Write(p)
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func randomBytes(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

func write(t *testing.T, p string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func pushOf(path string, data []byte) PushRequest {
	return PushRequest{Path: path, Size: int64(len(data)), Mode: "0640", ModTime: "2020-09-13T12:26:40Z", SHA256: sum(data), MakeDirs: true}
}

func wantRemote(t *testing.T, err error, contains string) {
	t.Helper()
	var re *RemoteError
	if !errors.As(err, &re) || !strings.Contains(re.Msg, contains) {
		t.Fatalf("error = %v, want a remote error containing %q", err, contains)
	}
}

func TestPullStreamsTheWholeFile(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	data := randomBytes(5*ChunkBytes + 17)
	p := filepath.Join(t.TempDir(), "big")
	write(t, p, data)
	if err := os.Chmod(p, 0o640); err != nil {
		t.Fatal(err)
	}
	var got bytes.Buffer
	res, err := c.Pull(t.Context(), PullRequest{Path: p}, &got)
	if err != nil || !bytes.Equal(got.Bytes(), data) {
		t.Fatalf("pull: %d bytes, %v", got.Len(), err)
	}
	if res.SHA256 != sum(data) || res.Size != int64(len(data)) {
		t.Errorf("trailer %+v", res)
	}
	if runtime.GOOS != "windows" && res.Mode != "0640" {
		t.Errorf("mode = %q", res.Mode)
	}
}

func TestPullEmptyFile(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	p := filepath.Join(t.TempDir(), "empty")
	write(t, p, nil)
	var got bytes.Buffer
	res, err := c.Pull(t.Context(), PullRequest{Path: p}, &got)
	if err != nil || got.Len() != 0 || res.SHA256 != sum(nil) {
		t.Fatalf("pull: %d bytes, %+v, %v", got.Len(), res, err)
	}
}

func TestPullResumeChecksThePrefix(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	data := randomBytes(3*ChunkBytes + 5)
	p := filepath.Join(t.TempDir(), "f")
	write(t, p, data)
	off := int64(ChunkBytes + 1)

	var got bytes.Buffer
	res, err := c.Pull(t.Context(), PullRequest{Path: p, Offset: off, PrefixSHA256: sum(data[:off])}, &got)
	if err != nil || !bytes.Equal(got.Bytes(), data[off:]) {
		t.Fatalf("resumed pull: %d bytes, %v", got.Len(), err)
	}
	if res.SHA256 != sum(data) {
		t.Errorf("the trailer carries the SHA-256 of the whole file, got %s", res.SHA256)
	}

	_, err = c.Pull(t.Context(), PullRequest{Path: p, Offset: off, PrefixSHA256: sum([]byte("other"))}, io.Discard)
	wantRemote(t, err, "differ")
	_, err = c.Pull(t.Context(), PullRequest{Path: p, Offset: int64(len(data)) + 1}, io.Discard)
	wantRemote(t, err, "beyond")
	// An offset at the end reads nothing and still reports the whole file's hash.
	res, err = c.Pull(t.Context(), PullRequest{Path: p, Offset: int64(len(data)), PrefixSHA256: sum(data)}, io.Discard)
	if err != nil || res.SHA256 != sum(data) {
		t.Errorf("pull at the end: %+v, %v", res, err)
	}
}

func TestPullRefusesWhatIsNotARegularFile(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	dir := t.TempDir()
	_, err := c.Pull(t.Context(), PullRequest{Path: dir}, io.Discard)
	wantRemote(t, err, "not a regular file")
	_, err = c.Pull(t.Context(), PullRequest{Path: filepath.Join(dir, "missing")}, io.Discard)
	if err == nil || IsConnError(err) {
		t.Errorf("missing file: %v", err)
	}
	if runtime.GOOS != "windows" {
		testutil.SpecialEntry(t, filepath.Join(dir, "fifo"))
		done := make(chan error, 1)
		go func() {
			_, err := c.Pull(t.Context(), PullRequest{Path: filepath.Join(dir, "fifo")}, io.Discard)
			done <- err
		}()
		select {
		case err := <-done:
			wantRemote(t, err, "not a regular file")
		case <-time.After(5 * time.Second):
			t.Fatal("pull of a FIFO blocked")
		}
	}
}

func TestPullCancelStopsTheTarget(t *testing.T) {
	c, d := connectWith(t, TargetOptions{})
	p := filepath.Join(t.TempDir(), "big")
	write(t, p, randomBytes(8*ChunkBytes))
	ctx, cancel := context.WithCancel(t.Context())
	var n int
	_, err := c.Pull(ctx, PullRequest{Path: p}, writerFunc(func(b []byte) (int, error) {
		if n += len(b); n > ChunkBytes {
			cancel()
		}
		return len(b), nil
	}))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("pull: %v", err)
	}
	d.wg.Wait() // the target's handler ended
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(b []byte) (int, error) { return f(b) }

func TestPushPlacesTheVerifiedFile(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	data := randomBytes(4*ChunkBytes + 3)
	dest := filepath.Join(t.TempDir(), "new", "dir", "f.bin")
	req := pushOf(dest, data)
	var last int64
	got, err := c.Push(t.Context(), req, bytes.NewReader(data), func(n int64) { last = n })
	if err != nil || got != sum(data) || last != int64(len(data)) {
		t.Fatalf("push: %s, %v, progress %d", got, err, last)
	}
	b, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(b, data) {
		t.Fatalf("destination: %d bytes, %v", len(b), err)
	}
	fi, _ := os.Stat(dest)
	if want := time.Date(2020, 9, 13, 12, 26, 40, 0, time.UTC); !fi.ModTime().Equal(want) {
		t.Errorf("mod_time = %s", fi.ModTime())
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o640 {
		t.Errorf("mode = %v", fi.Mode().Perm())
	}
	if _, err := os.Stat(dest + PartSuffix); !os.IsNotExist(err) {
		t.Errorf("the partial file is left: %v", err)
	}
}

func TestPushEmptyFile(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	dest := filepath.Join(t.TempDir(), "empty")
	if _, err := c.Push(t.Context(), pushOf(dest, nil), bytes.NewReader(nil), nil); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(dest); err != nil || fi.Size() != 0 {
		t.Fatalf("destination: %v, %v", fi, err)
	}
}

func TestPushOverwriteRules(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	dir := t.TempDir()
	dest := filepath.Join(dir, "f")
	write(t, dest, []byte("old"))
	data := []byte("new contents")
	_, err := c.Push(t.Context(), pushOf(dest, data), bytes.NewReader(data), nil)
	wantRemote(t, err, "overwrite")
	if b, _ := os.ReadFile(dest); string(b) != "old" {
		t.Errorf("the file was replaced without overwrite: %q", b)
	}
	req := pushOf(dest, data)
	req.Overwrite = true
	if _, err := c.Push(t.Context(), req, bytes.NewReader(data), nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dest); !bytes.Equal(b, data) {
		t.Errorf("the file was not replaced: %q", b)
	}
	// A directory is never replaced.
	req = pushOf(dir, data)
	req.Overwrite = true
	_, err = c.Push(t.Context(), req, bytes.NewReader(data), nil)
	wantRemote(t, err, "directory")
	// A missing parent needs make_dirs.
	req = pushOf(filepath.Join(dir, "no", "such", "f"), data)
	req.MakeDirs = false
	_, err = c.Push(t.Context(), req, bytes.NewReader(data), nil)
	wantRemote(t, err, "make_dirs")
}

func TestPushReplacesALinkOnlyWithOverwrite(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	write(t, target, []byte("keep"))
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	c, _ := connectWith(t, TargetOptions{})
	data := []byte("replacement")
	_, err := c.Push(t.Context(), pushOf(link, data), bytes.NewReader(data), nil)
	wantRemote(t, err, "overwrite")
	req := pushOf(link, data)
	req.Overwrite = true
	if _, err := c.Push(t.Context(), req, bytes.NewReader(data), nil); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink != 0 {
		t.Errorf("the link was not replaced by the file: %v, %v", fi, err)
	}
	if b, _ := os.ReadFile(target); string(b) != "keep" {
		t.Errorf("the link's target was written through: %q", b)
	}
}

func TestPushVerification(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	data := randomBytes(2*ChunkBytes + 1)
	dest := filepath.Join(t.TempDir(), "f")
	req := pushOf(dest, data)
	req.SHA256 = sum([]byte("something else"))
	_, err := c.Push(t.Context(), req, bytes.NewReader(data), nil)
	wantRemote(t, err, "SHA-256")
	for _, p := range []string{dest, dest + PartSuffix} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s is left after a failed verification: %v", p, err)
		}
	}
	// A source that ends before the announced size is an error on the sender's side, and the target keeps its partial file.
	req = pushOf(dest, data)
	_, err = c.Push(t.Context(), req, bytes.NewReader(data[:ChunkBytes]), nil)
	if err == nil {
		t.Fatal("a short source was accepted")
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Errorf("an incomplete file was put in place: %v", err)
	}
}

func TestPushResumesAfterALostConnection(t *testing.T) {
	c, d := connectWith(t, TargetOptions{})
	data := randomBytes(8*ChunkBytes + 99)
	dest := filepath.Join(t.TempDir(), "f")
	d.wrap = func(c net.Conn) net.Conn { return &cutAfter{Conn: c, left: 3*(ChunkBytes+5) + 2000} }
	_, err := c.Push(t.Context(), pushOf(dest, data), bytes.NewReader(data), nil)
	if !IsConnError(err) || failure.Cause(err) != failure.Uncertain(failure.Disconnected) {
		t.Fatalf("push over a cut stream: %v (%+v)", err, failure.Cause(err))
	}
	d.wg.Wait()
	part, err := os.ReadFile(dest + PartSuffix)
	if err != nil || !bytes.Equal(part, data[:3*ChunkBytes]) {
		t.Fatalf("partial file: %d bytes, %v", len(part), err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("the destination exists: %v", err)
	}

	d.wrap = nil
	req := pushOf(dest, data)
	req.Offset = int64(len(part))
	var sent int64
	counted := &countingReaderAt{r: bytes.NewReader(data), from: int64(len(part))}
	if _, err := c.Push(t.Context(), req, counted, func(n int64) { sent = n }); err != nil {
		t.Fatal(err)
	}
	if sent != int64(len(data)) {
		t.Errorf("progress ended at %d", sent)
	}
	// Besides the prefix hash, only the rest of the file is read from the source.
	if counted.beyond != int64(len(data)-len(part)) {
		t.Errorf("read %d bytes past the offset, want %d", counted.beyond, len(data)-len(part))
	}
	b, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(b, data) {
		t.Fatalf("destination: %d bytes, %v", len(b), err)
	}
	if _, err := os.Stat(dest + PartSuffix); !os.IsNotExist(err) {
		t.Errorf("the partial file is left: %v", err)
	}
}

// countingReaderAt counts the bytes read at or after from.
type countingReaderAt struct {
	r      io.ReaderAt
	from   int64
	mu     sync.Mutex
	beyond int64
}

func (c *countingReaderAt) ReadAt(p []byte, off int64) (int, error) {
	n, err := c.r.ReadAt(p, off)
	if off >= c.from {
		c.mu.Lock()
		c.beyond += int64(n)
		c.mu.Unlock()
	}
	return n, err
}

func TestPushRefusesAPartialFileThatDiffers(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	data := randomBytes(3 * ChunkBytes)
	dest := filepath.Join(t.TempDir(), "f")
	write(t, dest+PartSuffix, randomBytes(ChunkBytes))
	req := pushOf(dest, data)
	req.Offset = ChunkBytes
	_, err := c.Push(t.Context(), req, bytes.NewReader(data), nil)
	wantRemote(t, err, "differs")

	// A partial file shorter than the offset, and none at all.
	write(t, dest+PartSuffix, data[:100])
	_, err = c.Push(t.Context(), req, bytes.NewReader(data), nil)
	wantRemote(t, err, "fewer")
	os.Remove(dest + PartSuffix)
	_, err = c.Push(t.Context(), req, bytes.NewReader(data), nil)
	wantRemote(t, err, "no partial file")
}

func TestPushChecksFreeSpaceBeforeWriting(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	dir := t.TempDir()
	if _, ok := diskfree.Available(dir); !ok {
		t.Skip("the file system does not report free space")
	}
	dest := filepath.Join(dir, "huge")
	req := PushRequest{Path: dest, Size: 1 << 60}
	_, err := c.Push(t.Context(), req, bytes.NewReader(nil), nil)
	wantRemote(t, err, "not enough space")
	if _, err := os.Stat(dest + PartSuffix); !os.IsNotExist(err) {
		t.Errorf("a partial file was created: %v", err)
	}
}

func TestStat(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	dir := t.TempDir()
	write(t, filepath.Join(dir, "f"), []byte("abc"))
	st, err := c.Stat(t.Context(), filepath.Join(dir, "f"), false)
	if err != nil || !st.Exists || st.Type != "file" || st.Size != 3 {
		t.Fatalf("stat: %+v, %v", st, err)
	}
	if st.AvailableBytes == nil {
		if _, ok := diskfree.Available(dir); ok {
			t.Error("available_bytes missing")
		}
	}
	st, err = c.Stat(t.Context(), filepath.Join(dir, "missing"), false)
	if err != nil || st.Exists {
		t.Fatalf("missing: %+v, %v", st, err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink("f", filepath.Join(dir, "l")); err != nil {
			t.Fatal(err)
		}
		if st, _ = c.Stat(t.Context(), filepath.Join(dir, "l"), false); st.Type != "symlink" || st.LinkTarget != "f" {
			t.Errorf("link: %+v", st)
		}
		if st, _ = c.Stat(t.Context(), filepath.Join(dir, "l"), true); st.Type != "file" {
			t.Errorf("followed link: %+v", st)
		}
		os.Symlink("nowhere", filepath.Join(dir, "dangling"))
		if st, err = c.Stat(t.Context(), filepath.Join(dir, "dangling"), true); err != nil || st.Exists {
			t.Errorf("dangling link followed: %+v, %v", st, err)
		}
	}
}

func TestMkdirSymlinkRemove(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	dir := t.TempDir()
	deep := filepath.Join(dir, "a", "b", "c")
	for range 2 { // the second call finds it
		if err := c.Mkdir(t.Context(), deep); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(dir, "file"), []byte("x"))
	wantRemote(t, c.Mkdir(t.Context(), filepath.Join(dir, "file")), "not a directory")

	if runtime.GOOS != "windows" {
		link := filepath.Join(dir, "link")
		if err := c.Symlink(t.Context(), link, "a/b", false); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.Readlink(link); got != "a/b" {
			t.Errorf("link text = %q", got)
		}
		wantRemote(t, c.Symlink(t.Context(), link, "other", false), "overwrite")
		if err := c.Symlink(t.Context(), link, "other", true); err != nil {
			t.Fatal(err)
		}
		wantRemote(t, c.Symlink(t.Context(), filepath.Join(dir, "a"), "x", true), "directory")

		// A trailing slash would make the OS follow the link, so the target refuses it as the tool does.
		if err := c.Symlink(t.Context(), filepath.Join(dir, "todir"), "a", false); err != nil {
			t.Fatal(err)
		}
		wantRemote(t, c.Remove(t.Context(), filepath.Join(dir, "todir")+"/", false), "trailing path separator")
		if _, err := os.Lstat(filepath.Join(dir, "todir")); err != nil {
			t.Errorf("the link was removed: %v", err)
		}
		if err := c.Remove(t.Context(), filepath.Join(dir, "todir"), false); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, "a")); err != nil {
			t.Errorf("the link's target was removed: %v", err)
		}
		if _, err := os.Lstat(filepath.Join(dir, "todir")); !os.IsNotExist(err) {
			t.Errorf("the link is left: %v", err)
		}
	}
	wantRemote(t, c.Remove(t.Context(), filepath.Join(dir, "a"), false), "non-empty")
	if err := c.Remove(t.Context(), deep, false); err != nil {
		t.Fatal(err)
	}
	wantRemote(t, c.Remove(t.Context(), filepath.Join(dir, "gone"), false), "")
	if err := c.Remove(t.Context(), filepath.Join(dir, "gone"), true); err != nil {
		t.Errorf("missing_ok: %v", err)
	}
}

func TestRemoveRefusesProtectedPaths(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	root := string(filepath.Separator)
	if runtime.GOOS == "windows" {
		root = filepath.VolumeName(t.TempDir()) + `\`
	}
	wantRemote(t, c.Remove(t.Context(), root, false), "refusing")
	if home, err := os.UserHomeDir(); err == nil {
		wantRemote(t, c.Remove(t.Context(), home, false), "refusing")
	}
}

func TestManifestStreamsEntriesAndSkipsExcludedTrees(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	root := t.TempDir()
	write(t, filepath.Join(root, "a.txt"), []byte("a"))
	write(t, filepath.Join(root, "sub", "b.txt"), []byte("bb"))
	write(t, filepath.Join(root, "sub", "skip.pyc"), []byte("x"))
	write(t, filepath.Join(root, "node_modules", "pkg", "index.js"), []byte("js"))
	write(t, filepath.Join(root, ".git", "HEAD"), []byte("ref"))
	if err := os.MkdirAll(filepath.Join(root, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if err := os.Symlink("a.txt", filepath.Join(root, "link")); err != nil {
			t.Fatal(err)
		}
	}
	// A directory that cannot be read proves that an excluded tree is not walked: reading it would
	// be counted as skipped.
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		locked := filepath.Join(root, "node_modules", "locked")
		os.MkdirAll(locked, 0o755)
		write(t, filepath.Join(locked, "secret"), []byte("s"))
		os.Chmod(locked, 0)
		t.Cleanup(func() { os.Chmod(locked, 0o755) })
	}
	m, err := c.Manifest(t.Context(), ManifestRequest{Path: root, Exclude: []string{"node_modules", ".git", "*.pyc"}})
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, f := range m.Files {
		files = append(files, f.Path)
		if f.SHA256 != sum([]byte(map[string]string{"a.txt": "a", "sub/b.txt": "bb"}[f.Path])) {
			t.Errorf("%s: sha256 %s", f.Path, f.SHA256)
		}
	}
	if !slices.Equal(files, []string{"a.txt", "sub/b.txt"}) {
		t.Errorf("files = %v", files)
	}
	if !slices.Equal(m.Dirs, []string{"empty", "sub"}) {
		t.Errorf("dirs = %v", m.Dirs)
	}
	if runtime.GOOS != "windows" && (len(m.Links) != 1 || m.Links[0].Path != "link" || m.Links[0].Target != "a.txt") {
		t.Errorf("links = %v", m.Links)
	}
	// Excluded entries are listed by path only, so that a delete knows what a directory holds.
	for _, p := range []string{".git", "node_modules", "sub/skip.pyc"} {
		if !slices.Contains(m.Others, p) {
			t.Errorf("%s is not listed as excluded: %v", p, m.Others)
		}
	}
	if m.Skipped != 0 {
		t.Errorf("skipped = %d: an excluded tree was walked", m.Skipped)
	}
	if m.Root != root {
		t.Errorf("root = %q", m.Root)
	}
}

func TestManifestOfAFileAndOfALinkedRoot(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	dir := t.TempDir()
	write(t, filepath.Join(dir, "rel", "f"), []byte("data"))
	m, err := c.Manifest(t.Context(), ManifestRequest{Path: filepath.Join(dir, "rel", "f")})
	if err != nil || len(m.Files) != 1 || m.Files[0].Path != "f" || m.Files[0].SHA256 != sum([]byte("data")) {
		t.Fatalf("file: %+v, %v", m, err)
	}
	link := filepath.Join(dir, "current")
	testutil.LinkDir(t, filepath.Join(dir, "rel"), link)
	m, err = c.Manifest(t.Context(), ManifestRequest{Path: link})
	if err != nil || len(m.Files) != 1 || m.Files[0].Path != "f" {
		t.Fatalf("linked root: %+v, %v", m, err)
	}
	_, err = c.Manifest(t.Context(), ManifestRequest{Path: filepath.Join(dir, "missing")})
	if err == nil || IsConnError(err) {
		t.Errorf("missing root: %v", err)
	}
	_, err = c.Manifest(t.Context(), ManifestRequest{Path: dir, Exclude: []string{"["}})
	wantRemote(t, err, "exclude")
}

func TestManifestFollowSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs symbolic links")
	}
	c, _ := connectWith(t, TargetOptions{})
	root := t.TempDir()
	write(t, filepath.Join(root, "real"), []byte("data"))
	os.Symlink("real", filepath.Join(root, "alias"))
	os.Symlink("nowhere", filepath.Join(root, "dangling"))
	m, err := c.Manifest(t.Context(), ManifestRequest{Path: root})
	if err != nil || len(m.Files) != 1 || len(m.Links) != 2 {
		t.Fatalf("without following: %+v, %v", m, err)
	}
	m, err = c.Manifest(t.Context(), ManifestRequest{Path: root, FollowSymlinks: true})
	if err != nil || len(m.Files) != 2 || len(m.Links) != 1 || m.Links[0].Path != "dangling" {
		t.Fatalf("following: %+v, %v", m, err)
	}
}

// A manifest has no size limit of its own: it is streamed entry by entry.
func TestManifestOfManyFiles(t *testing.T) {
	c, _ := connectWith(t, TargetOptions{})
	root := t.TempDir()
	const n = 4000
	for i := range n {
		write(t, filepath.Join(root, fmt.Sprintf("d%02d", i%40), fmt.Sprintf("file-%05d-with-a-long-name-to-fill-the-listing.txt", i)), []byte{byte(i)})
	}
	m, err := c.Manifest(t.Context(), ManifestRequest{Path: root})
	if err != nil || len(m.Files) != n || len(m.Dirs) != 40 {
		t.Fatalf("manifest: %d files, %d dirs, %v", len(m.Files), len(m.Dirs), err)
	}
}

func TestManifestCancel(t *testing.T) {
	c, d := connectWith(t, TargetOptions{})
	root := t.TempDir()
	for i := range 300 {
		write(t, filepath.Join(root, fmt.Sprintf("f%03d", i)), randomBytes(64<<10))
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.Manifest(ctx, ManifestRequest{Path: root}); err == nil {
		t.Fatal("a cancelled manifest succeeded")
	}
	d.wg.Wait()
}

func TestPolicyReadOnlyRefusesChanges(t *testing.T) {
	c, _ := connect(t, policy.Options{ReadOnly: true})
	dir := t.TempDir()
	write(t, filepath.Join(dir, "f"), []byte("data"))
	data := []byte("new")
	_, err := c.Push(t.Context(), pushOf(filepath.Join(dir, "g"), data), bytes.NewReader(data), nil)
	if failure.Cause(err) != failure.Reject(failure.Denied) {
		t.Fatal(err)
	}
	wantRemote(t, err, "the target is read-only (started without --allow-write), so transfers cannot")
	wantRemote(t, c.Mkdir(t.Context(), filepath.Join(dir, "d")), "the target is read-only (started without --allow-write), so transfers cannot")
	wantRemote(t, c.Symlink(t.Context(), filepath.Join(dir, "l"), "f", false), "the target is read-only (started without --allow-write), so transfers cannot")
	wantRemote(t, c.Remove(t.Context(), filepath.Join(dir, "f"), false), "the target is read-only (started without --allow-write), so transfers cannot")
	for _, p := range []string{"g", "d", "l"} {
		if _, err := os.Lstat(filepath.Join(dir, p)); !os.IsNotExist(err) {
			t.Errorf("%s was created in read-only mode: %v", p, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "f")); err != nil {
		t.Errorf("f was removed in read-only mode: %v", err)
	}
	// Reading is still possible.
	if _, err := c.Pull(t.Context(), PullRequest{Path: filepath.Join(dir, "f")}, io.Discard); err != nil {
		t.Errorf("pull: %v", err)
	}
	if _, err := c.Manifest(t.Context(), ManifestRequest{Path: dir}); err != nil {
		t.Errorf("manifest: %v", err)
	}
	if _, err := c.Stat(t.Context(), dir, false); err != nil {
		t.Errorf("stat: %v", err)
	}
}

func TestPolicyAllowPaths(t *testing.T) {
	base := t.TempDir()
	allowed, readOnly, outside := filepath.Join(base, "rw"), filepath.Join(base, "ro"), filepath.Join(base, "out")
	for _, d := range []string{allowed, readOnly, outside} {
		os.MkdirAll(d, 0o755)
		write(t, filepath.Join(d, "f"), []byte("data"))
	}
	c, _ := connect(t, policy.Options{AllowPaths: []string{allowed}, AllowReadPaths: []string{readOnly}})
	data := []byte("new")

	if _, err := c.Pull(t.Context(), PullRequest{Path: filepath.Join(allowed, "f")}, io.Discard); err != nil {
		t.Errorf("pull in an allowed path: %v", err)
	}
	if _, err := c.Pull(t.Context(), PullRequest{Path: filepath.Join(readOnly, "f")}, io.Discard); err != nil {
		t.Errorf("pull in a read-only path: %v", err)
	}
	_, err := c.Pull(t.Context(), PullRequest{Path: filepath.Join(outside, "f")}, io.Discard)
	wantRemote(t, err, "policy")
	_, err = c.Manifest(t.Context(), ManifestRequest{Path: outside})
	wantRemote(t, err, "policy")
	_, err = c.Stat(t.Context(), filepath.Join(outside, "f"), false)
	wantRemote(t, err, "policy")

	if _, err := c.Push(t.Context(), pushOf(filepath.Join(allowed, "g"), data), bytes.NewReader(data), nil); err != nil {
		t.Errorf("push into an allowed path: %v", err)
	}
	for _, d := range []string{readOnly, outside} {
		_, err = c.Push(t.Context(), pushOf(filepath.Join(d, "g"), data), bytes.NewReader(data), nil)
		wantRemote(t, err, "policy")
		wantRemote(t, c.Mkdir(t.Context(), filepath.Join(d, "dir")), "policy")
		wantRemote(t, c.Symlink(t.Context(), filepath.Join(d, "l"), "f", false), "policy")
		wantRemote(t, c.Remove(t.Context(), filepath.Join(d, "f"), false), "policy")
		for _, p := range []string{"g", "g" + PartSuffix, "dir", "l"} {
			if _, err := os.Lstat(filepath.Join(d, p)); !os.IsNotExist(err) {
				t.Errorf("%s/%s was created: %v", d, p, err)
			}
		}
		if _, err := os.Stat(filepath.Join(d, "f")); err != nil {
			t.Errorf("%s/f was removed: %v", d, err)
		}
	}
}

// A link inside an allowed tree that points out of it is not a way out: a write through it is
// checked at the link's target, and replacing the link itself is an entry change inside the tree.
func TestPolicyLinkOutOfAllowedPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs symbolic links")
	}
	base := t.TempDir()
	allowed, outside := filepath.Join(base, "rw"), filepath.Join(base, "out")
	os.MkdirAll(allowed, 0o755)
	os.MkdirAll(outside, 0o755)
	os.Symlink(outside, filepath.Join(allowed, "escape"))
	c, _ := connect(t, policy.Options{AllowPaths: []string{allowed}})
	data := []byte("new")
	_, err := c.Push(t.Context(), pushOf(filepath.Join(allowed, "escape", "g"), data), bytes.NewReader(data), nil)
	wantRemote(t, err, "policy")
	if _, err := os.Stat(filepath.Join(outside, "g")); !os.IsNotExist(err) {
		t.Errorf("written through the link: %v", err)
	}
	_, err = c.Manifest(t.Context(), ManifestRequest{Path: filepath.Join(allowed, "escape")})
	wantRemote(t, err, "policy")
}

func TestPolicyToolSelectionAndConfirm(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "f"), []byte("data"))
	data := []byte("new")

	c, _ := connect(t, policy.Options{Tools: "all,-fs_write,-fs_remove"})
	_, err := c.Push(t.Context(), pushOf(filepath.Join(dir, "g"), data), bytes.NewReader(data), nil)
	wantRemote(t, err, "fs_write is not enabled")
	wantRemote(t, c.Remove(t.Context(), filepath.Join(dir, "f"), false), "fs_remove is not enabled")
	if err := c.Mkdir(t.Context(), filepath.Join(dir, "d")); err != nil {
		t.Errorf("mkdir with fs_mkdir enabled: %v", err)
	}

	c, _ = connect(t, policy.Options{Confirm: "fs_write,fs_remove"})
	_, err = c.Push(t.Context(), pushOf(filepath.Join(dir, "g"), data), bytes.NewReader(data), nil)
	wantRemote(t, err, "confirmation")
	wantRemote(t, c.Remove(t.Context(), filepath.Join(dir, "f"), false), "confirmation")
	if _, err := os.Stat(filepath.Join(dir, "f")); err != nil {
		t.Errorf("f was removed without confirmation: %v", err)
	}
}

func TestRegisterFollowsTheFileTools(t *testing.T) {
	for _, tc := range []struct {
		tools string
		want  bool
	}{
		{"all", true},
		{"all,-fs_write", true},
		{"all,-fs_manifest", false},
		{"all,-fs_read", false},
	} {
		pol, err := policy.New(policy.Options{Tools: tc.tools}, known)
		if err != nil {
			t.Fatal(err)
		}
		var opt channel.Options
		NewTarget(TargetOptions{Policy: pol}).Register(&opt)
		if got := slices.Contains(opt.Features, channel.FileTransfer); got != tc.want {
			t.Errorf("--tools %s: file_transfer advertised = %v, want %v", tc.tools, got, tc.want)
		}
	}
}

func TestUnknownOperationAndMissingPath(t *testing.T) {
	_, d := connectWith(t, TargetOptions{})
	for _, req := range []Request{{Op: "format-disk", Path: "/"}, {Op: OpPull}} {
		conn, _ := d.Dial(t.Context(), "", "", 0, 0)
		fw, fr := newFrameWriter(conn), newFrameReader(conn)
		if err := fw.writeJSON(frameRequest, req); err != nil {
			t.Fatal(err)
		}
		var h Header
		if err := fr.readJSON(frameHeader, &h); err != nil || h.Error == "" {
			t.Errorf("%+v: header %+v, %v", req, h, err)
		}
		conn.Close()
	}
}

// Every operation leaves one audit event with the path, the bytes, the SHA-256 for files, the
// duration and the result.
func TestAuditEvents(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "audit.log")
	al, err := audit.Open(logPath)
	if err != nil {
		t.Fatal(err)
	}
	c, d := connectWith(t, TargetOptions{Audit: al})
	dir := t.TempDir()
	data := randomBytes(ChunkBytes + 7)
	dest := filepath.Join(dir, "f")
	if _, err := c.Push(t.Context(), pushOf(dest, data), bytes.NewReader(data), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Pull(t.Context(), PullRequest{Path: dest}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Manifest(t.Context(), ManifestRequest{Path: dir}); err != nil {
		t.Fatal(err)
	}
	_, err = c.Pull(t.Context(), PullRequest{Path: filepath.Join(dir, "missing")}, io.Discard)
	if err == nil {
		t.Fatal("pull of a missing file succeeded")
	}
	d.wg.Wait()

	events := map[string][]map[string]any{}
	for _, r := range testutil.ParseAuditLog(t, testutil.ReadAuditLog(t, logPath)) {
		name, _ := r["msg"].(string)
		events[name] = append(events[name], r)
	}
	for _, name := range []string{"transfer_push", "transfer_pull"} {
		if len(events[name]) == 0 {
			t.Fatalf("no %s event in %v", name, events)
		}
	}
	push, pull := events["transfer_push"][0], events["transfer_pull"][0]
	for _, e := range []map[string]any{push, pull} {
		if e["path"] != dest || e["bytes"] != float64(len(data)) || e["sha256"] != sum(data) || e["result"] != "ok" {
			t.Errorf("event %v", e)
		}
		if _, ok := e["duration_ms"]; !ok {
			t.Errorf("event without a duration: %v", e)
		}
	}
	if len(events["transfer_manifest"]) != 1 || events["transfer_manifest"][0]["result"] != "ok" {
		t.Errorf("manifest events: %v", events["transfer_manifest"])
	}
	failed := events["transfer_pull"][1]
	if failed["result"] != "error" || !strings.Contains(fmt.Sprint(failed["error"]), "missing") {
		t.Errorf("failed pull event: %v", failed)
	}
}

// The data of a transfer is never altered: it does not pass through output redaction, whatever
// the file contains and whatever the policy redacts.
func TestDataIsNotRedacted(t *testing.T) {
	c, _ := connect(t, policy.Options{Redact: true, RedactPatterns: []string{`[A-Za-z]+`}})
	data := []byte("password=hunter2 api_key=ABCDEF0123456789 secret token\n" + strings.Repeat("Bearer abcdefghijklmnop\n", 1000))
	dir := t.TempDir()
	src := filepath.Join(dir, "secrets.txt")
	write(t, src, data)
	var got bytes.Buffer
	if _, err := c.Pull(t.Context(), PullRequest{Path: src}, &got); err != nil || !bytes.Equal(got.Bytes(), data) {
		t.Fatalf("pull altered the data: %v", err)
	}
	dest := filepath.Join(dir, "copy.txt")
	if _, err := c.Push(t.Context(), pushOf(dest, data), bytes.NewReader(data), nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dest); !bytes.Equal(b, data) {
		t.Error("push altered the data")
	}
}

func TestFramesRejectOversizedPayloads(t *testing.T) {
	var buf bytes.Buffer
	fw := newFrameWriter(&buf)
	if err := fw.write(frameHeader, make([]byte, maxControlFrame+1)); err != nil {
		t.Fatal(err)
	}
	fw.flush()
	if _, _, err := newFrameReader(&buf).read(); !errors.Is(err, errProtocol) {
		t.Errorf("read: %v", err)
	}
	buf.Reset()
	fw.write(frameData, make([]byte, ChunkBytes))
	fw.flush()
	if typ, p, err := newFrameReader(&buf).read(); err != nil || typ != frameData || len(p) != ChunkBytes {
		t.Errorf("data frame: %q, %d bytes, %v", typ, len(p), err)
	}
	if _, _, err := newFrameReader(bytes.NewReader([]byte{frameData, 0, 0})).read(); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("truncated frame: %v", err)
	}
}

func TestConnErrorCause(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want failure.Info
	}{
		{io.ErrClosedPipe, failure.Uncertain(failure.Disconnected)},
		{&channel.Error{Code: channel.CodeClosed}, failure.Uncertain(failure.Disconnected)},
		{channel.ErrAborted, failure.Uncertain(failure.Disconnected)},
		{channel.ErrLimit, failure.Uncertain(failure.Unknown)},
		{errProtocol, failure.Uncertain(failure.Unknown)},
	} {
		if err := connError(tt.err); !IsConnError(err) || !errors.Is(err, tt.err) || failure.Cause(err) != tt.want {
			t.Errorf("%v: %+v", err, failure.Cause(err))
		}
	}
}
