package bridge

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/server"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// resumeChunk is the chunk size of the transfers in these tests, small to keep the files small.
const resumeChunk = 64 << 10

// link is a connection from a transfer to a target backscratcher that records the calls and can
// break them. Each test call of push or pull uses a new link, as a new bridge does after a reconnection;
// the target's files stay, since the target works on the test's directories.
type link struct {
	t  *testing.T
	ss *mcp.ServerSession

	mu     sync.Mutex
	calls  []string
	sent   int64 // bytes of content sent with fs_write
	writes int
	reads  []int64 // offsets of the fs_read calls
	// hook runs before each call to the target. A result or an error is returned instead of
	// making the call; both nil makes the call.
	hook func(ctx context.Context, name string, args map[string]any) (mcp.Result, error)
}

// newLink connects a transfer to a new target session.
func newLink(t *testing.T, hook func(l *link, ctx context.Context, name string, args map[string]any) (mcp.Result, error)) (*link, *transfer) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	cfg := config.Default()
	cfg.LogFile = ""
	al, _ := audit.Open("")
	pol, err := server.NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	s, closeServer := server.New(cfg, server.Session{Policy: pol, Audit: al})
	st, ct := mcp.NewInMemoryTransports()
	ss, err := s.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	l := &link{t: t, ss: ss}
	if hook != nil {
		l.hook = func(ctx context.Context, name string, args map[string]any) (mcp.Result, error) {
			return hook(l, ctx, name, args)
		}
	}
	c := mcp.NewClient(&mcp.Implementation{Name: wire.BridgeClientName}, nil)
	c.AddSendingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if p, ok := req.GetParams().(*mcp.CallToolParams); ok && method == "tools/call" {
				args, _ := p.Arguments.(map[string]any)
				if res, err := l.record(ctx, p.Name, args); res != nil || err != nil {
					return res, err
				}
			}
			return next(ctx, method, req)
		}
	})
	cs, err := c.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close(); ss.Close(); closeServer(); cancel() })
	return l, &transfer{remote: cs, local: policy.Unrestricted(), chunk: resumeChunk}
}

func (l *link) record(ctx context.Context, name string, args map[string]any) (mcp.Result, error) {
	l.mu.Lock()
	l.calls = append(l.calls, name)
	switch name {
	case "fs_write":
		l.writes++
	case "fs_read":
		off, _ := args["offset"].(int64)
		l.reads = append(l.reads, off)
	}
	l.mu.Unlock()
	if l.hook != nil {
		if res, err := l.hook(ctx, name, args); res != nil || err != nil {
			return res, err
		}
	}
	if name == "fs_write" {
		b, _ := base64.StdEncoding.DecodeString(args["content"].(string))
		l.mu.Lock()
		l.sent += int64(len(b))
		l.mu.Unlock()
	}
	return nil, nil
}

func (l *link) count(name string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, c := range l.calls {
		if c == name {
			n++
		}
	}
	return n
}

// onWrite returns a hook that runs fn at the nth fs_write (1-based).
func onWrite(n int, fn func(l *link, ctx context.Context, args map[string]any) (mcp.Result, error)) func(*link, context.Context, string, map[string]any) (mcp.Result, error) {
	return onCall("fs_write", n, fn)
}

// onRead returns a hook that runs fn at the nth fs_read (1-based).
func onRead(n int, fn func(l *link, ctx context.Context, args map[string]any) (mcp.Result, error)) func(*link, context.Context, string, map[string]any) (mcp.Result, error) {
	return onCall("fs_read", n, fn)
}

func onCall(tool string, n int, fn func(l *link, ctx context.Context, args map[string]any) (mcp.Result, error)) func(*link, context.Context, string, map[string]any) (mcp.Result, error) {
	return func(l *link, ctx context.Context, name string, args map[string]any) (mcp.Result, error) {
		if name != tool {
			return nil, nil
		}
		if l.count(tool) != n {
			return nil, nil
		}
		return fn(l, ctx, args)
	}
}

// randomFile writes size random bytes to a new local file and returns its path and contents.
func randomFile(t *testing.T, dir, name string, size int) (string, []byte) {
	t.Helper()
	data := make([]byte, size)
	rand.Read(data)
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p, data
}

func pushFile(t *testing.T, ctx context.Context, tr *transfer, local, remote string, parallel int) (TransferOutput, error) {
	t.Helper()
	_, out, err := tr.push(ctx, nil, TransferInput{LocalPath: local, RemotePath: remote, Parallel: parallel})
	return out, err
}

func wantContents(t *testing.T, p string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(p)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("%s: %d bytes, %v; want %d bytes", p, len(got), err, len(want))
	}
	if _, err := os.Stat(p + partSuffix); !os.IsNotExist(err) {
		t.Errorf("the partial file is left: %v", err)
	}
}

func wantPart(t *testing.T, p string, want []byte) {
	t.Helper()
	got, err := os.ReadFile(p + partSuffix)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("partial file: %d bytes, %v; want %d bytes", len(got), err, len(want))
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Errorf("the target file exists: %v", err)
	}
}

// A push whose connection is lost keeps the partial file, and the same push on the next connection
// sends only the rest of the file.
func TestPushResumesAfterDisconnect(t *testing.T) {
	local, data := randomFile(t, t.TempDir(), "big.bin", 10*resumeChunk+123)
	remote := filepath.Join(t.TempDir(), "big.bin")
	sourceTime := setFileModTime(t, local, time.Unix(1600000000, 123456700))

	l, tr := newLink(t, onWrite(4, func(l *link, _ context.Context, _ map[string]any) (mcp.Result, error) {
		l.ss.Close() // the target goes away, as when ssh ends
		return nil, nil
	}))
	out, err := pushFile(t, context.Background(), tr, local, remote, 1)
	if err != nil || out.Failed != 1 || out.Files[0].Result != "error" {
		t.Fatalf("interrupted push: %+v, %v", out, err)
	}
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
	l, tr := newLink(t, onWrite(3, func(_ *link, ctx context.Context, _ map[string]any) (mcp.Result, error) {
		cancel()
		return nil, ctx.Err()
	}))
	if _, err := pushFile(t, ctx, tr, local, remote, 1); err == nil {
		t.Fatal("the cancelled push succeeded")
	}
	if l.count("fs_remove") != 0 {
		t.Error("the cancelled push asked to remove the partial file")
	}
	wantPart(t, remote, data[:2*resumeChunk])

	l, tr = newLink(t, nil)
	out, err := pushFile(t, context.Background(), tr, local, remote, 1)
	if err != nil || out.Transferred != 1 || out.Files[0].ResumedBytes != 2*resumeChunk {
		t.Fatalf("resumed push: %+v, %v", out, err)
	}
	if want := int64(len(data) - 2*resumeChunk); l.sent != want {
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
			var hook func(*link, context.Context, string, map[string]any) (mcp.Result, error)
			if tc.deny {
				// The first fs_manifest of the partial file is the check before sending; the
				// verification after sending reads the same path and is allowed.
				var once sync.Once
				hook = func(_ *link, _ context.Context, name string, args map[string]any) (mcp.Result, error) {
					var res mcp.Result
					if p, _ := args["path"].(string); name == "fs_manifest" && strings.HasSuffix(p, partSuffix) {
						once.Do(func() {
							res = &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "policy: denied"}}}
						})
					}
					return res, nil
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

// A write that the target refuses removes the partial file, as other errors do.
func TestPushRemovesPartOnWriteError(t *testing.T) {
	local, _ := randomFile(t, t.TempDir(), "f.bin", 4*resumeChunk)
	remote := filepath.Join(t.TempDir(), "f.bin")
	l, tr := newLink(t, onWrite(3, func(_ *link, _ context.Context, args map[string]any) (mcp.Result, error) {
		args["offset"] = -1 // the target refuses the write
		return nil, nil
	}))
	out, err := pushFile(t, context.Background(), tr, local, remote, 1)
	if err != nil || out.Failed != 1 || !strings.Contains(out.Files[0].Error, "offset must not be negative") {
		t.Fatalf("push: %+v, %v", out, err)
	}
	if l.count("fs_remove") != 1 {
		t.Error("the partial file was not removed")
	}
	if _, err := os.Stat(remote + partSuffix); !os.IsNotExist(err) {
		t.Errorf("the partial file is left: %v", err)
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
	// One manifest of the directory, and one verification per file.
	if got := l.count("fs_manifest"); got != 1+len(files) {
		t.Errorf("fs_manifest calls = %d, want %d", got, 1+len(files))
	}
}

// Without a partial file, a push makes the same calls as before resuming existed, plus one check
// of the partial file for a single file.
func TestPushCallsWithoutPartialFile(t *testing.T) {
	local, _ := randomFile(t, t.TempDir(), "f.bin", 2*resumeChunk+1)
	remote := filepath.Join(t.TempDir(), "f.bin")
	sourceTime := setFileModTime(t, local, time.Unix(1600000000, 123456700))
	l, tr := newLink(t, func(_ *link, _ context.Context, name string, args map[string]any) (mcp.Result, error) {
		if name == "fs_write" && args["mod_time"] != sourceTime.UTC().Format(time.RFC3339Nano) {
			t.Errorf("fs_write at offset %v: mod_time = %v, want %v", args["offset"], args["mod_time"], sourceTime)
		}
		return nil, nil
	})
	if out, err := pushFile(t, context.Background(), tr, local, remote, 1); err != nil || out.Transferred != 1 || out.Files[0].ResumedBytes != 0 {
		t.Fatalf("push: %+v, %v", out, err)
	}
	want := []string{
		"fs_stat", "fs_stat", "fs_stat", // destination, then free space of the destination and its parent
		"fs_manifest", // the check of the partial file
		"fs_write", "fs_write", "fs_write", "fs_manifest", "fs_move",
	}
	if !slices.Equal(l.calls, want) {
		t.Errorf("calls:\n%v\nwant\n%v", l.calls, want)
	}
}
