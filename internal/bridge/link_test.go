package bridge

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/server"
	xfer "github.com/hondarer/backscratcher-mcp/internal/transfer"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// resumeChunk is the size of the data frames of a transfer; the resume tests cut streams between them.
const resumeChunk = xfer.ChunkBytes

// Frame types of the transfer protocol (see package transfer). The tests write them themselves to
// stand in for a target and to cut streams between frames.
const (
	frameRequest byte = 'Q'
	frameHeader  byte = 'H'
	frameEntry   byte = 'E'
	frameData    byte = 'D'
	frameTrailer byte = 'T'
)

func readFrame(r io.Reader) (byte, []byte, error) {
	var hdr [5]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return 0, nil, err
	}
	p := make([]byte, binary.BigEndian.Uint32(hdr[1:]))
	_, err := io.ReadFull(r, p)
	return hdr[0], p, err
}

// writeFrame writes a frame in one Write, as the protocol's writers do.
func writeFrame(w io.Writer, typ byte, p []byte) error {
	b := make([]byte, 5+len(p))
	b[0] = typ
	binary.BigEndian.PutUint32(b[1:], uint32(len(p)))
	copy(b[5:], p)
	_, err := w.Write(b)
	return err
}

func writeJSONFrame(w io.Writer, typ byte, v any) error {
	b, _ := json.Marshal(v)
	return writeFrame(w, typ, b)
}

// answer is what a link's hook answers in place of the target.
type answer struct {
	err      string     // the operation fails with this message
	stat     *xfer.Stat // the result of a stat
	manifest *wire.FsManifestOutput
	content  []byte // the file of a pull
}

func (a *answer) write(w io.Writer) {
	if a.err != "" {
		writeJSONFrame(w, frameHeader, xfer.Header{Error: a.err})
		writeJSONFrame(w, frameTrailer, xfer.Trailer{Error: a.err})
		return
	}
	switch {
	case a.stat != nil:
		writeJSONFrame(w, frameHeader, xfer.Header{Stat: a.stat})
		writeJSONFrame(w, frameTrailer, xfer.Trailer{})
	case a.manifest != nil:
		writeJSONFrame(w, frameHeader, xfer.Header{Root: a.manifest.Root})
		for _, e := range a.manifest.Files {
			writeJSONFrame(w, frameEntry, xfer.Entry{Kind: xfer.KindFile, Path: e.Path, Size: e.Size, Mode: e.Mode, SHA256: e.SHA256, ModTime: e.ModTime})
		}
		for _, d := range a.manifest.Dirs {
			writeJSONFrame(w, frameEntry, xfer.Entry{Kind: xfer.KindDir, Path: d})
		}
		for _, l := range a.manifest.Links {
			writeJSONFrame(w, frameEntry, xfer.Entry{Kind: xfer.KindLink, Path: l.Path, Target: l.Target})
		}
		for _, o := range a.manifest.Others {
			writeJSONFrame(w, frameEntry, xfer.Entry{Kind: xfer.KindOther, Path: o})
		}
		writeJSONFrame(w, frameTrailer, xfer.Trailer{Skipped: a.manifest.Skipped})
	default:
		sum := sha256.Sum256(a.content)
		writeJSONFrame(w, frameHeader, xfer.Header{Size: int64(len(a.content))})
		if len(a.content) > 0 {
			writeFrame(w, frameData, a.content)
		}
		writeJSONFrame(w, frameTrailer, xfer.Trailer{SHA256: hex.EncodeToString(sum[:]), Size: int64(len(a.content))})
	}
}

// opName gives the name that the link's hooks and counters use for an operation.
var opName = map[string]string{
	xfer.OpManifest: "fs_manifest", xfer.OpPull: "fs_read", xfer.OpPush: "fs_write",
	xfer.OpStat: "fs_stat", xfer.OpMkdir: "fs_mkdir", xfer.OpSymlink: "fs_symlink", xfer.OpRemove: "fs_remove",
}

// link is a connection from a transfer to a target backscratcher that records the operations and
// can break them: it is a proxy between the stream of the transfer client and the target's
// handler, which works on frames. Each test call of push or pull uses a new link, as a new bridge
// does after a reconnection; the target's files stay, since the target works on the test's directories.
type link struct {
	t      *testing.T
	target *xfer.Target
	ctx    context.Context

	mu    sync.Mutex
	calls []string
	sent  int64   // bytes of file data the transfer sent
	reads []int64 // offsets of the pulls
	// hook runs before each operation reaches the target and may change the request. A non-nil
	// answer is returned to the transfer instead of making the call.
	hook func(l *link, name string, req *xfer.Request) *answer
	// cutSent and cutRead cut the stream before the n-th data frame that the transfer sends, or
	// that the target sends, as when the connection is lost (0 does not cut).
	cutSent, cutRead int
	// onSent and onRead run after the n-th (1-based) data frame that the transfer sent, or that the
	// target sent, was passed on.
	onSent, onRead func(n int)
	served         sync.WaitGroup // the target's handlers
}

// newLink connects a transfer to a new target session.
func newLink(t *testing.T, hook func(l *link, name string, req *xfer.Request) *answer) (*link, *transfer) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	cfg := config.Default()
	cfg.LogFile = ""
	al, _ := audit.Open("")
	pol, err := server.NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	l := &link{t: t, ctx: ctx, hook: hook, target: xfer.NewTarget(xfer.TargetOptions{Policy: pol, Audit: al})}
	return l, &transfer{client: xfer.NewClient(l), local: policy.Unrestricted()}
}

// Dial implements xfer.Dialer.
func (l *link) Dial(ctx context.Context, _, _ string, _ int, _ uint64) (net.Conn, error) {
	client, a := net.Pipe()
	go l.proxy(a)
	return client, nil
}

func (l *link) proxy(a net.Conn) {
	defer a.Close()
	typ, p, err := readFrame(a)
	if err != nil || typ != frameRequest {
		return
	}
	var req xfer.Request
	if json.Unmarshal(p, &req) != nil {
		return
	}
	name := opName[req.Op]
	l.mu.Lock()
	l.calls = append(l.calls, name)
	if req.Op == xfer.OpPull {
		l.reads = append(l.reads, req.Offset)
	}
	hook, cutSent, cutRead := l.hook, l.cutSent, l.cutRead
	l.mu.Unlock()
	if hook != nil {
		if ans := hook(l, name, &req); ans != nil {
			ans.write(a)
			return
		}
	}
	b, _ := json.Marshal(req)
	b2, s := net.Pipe()
	defer b2.Close()
	l.served.Add(1)
	go func() {
		defer l.served.Done()
		defer s.Close()
		l.target.Serve(l.ctx, s)
	}()
	if err := writeFrame(b2, frameRequest, b); err != nil {
		return
	}
	cut := func() { a.Close(); b2.Close() }
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { // transfer to target
		defer wg.Done()
		n := 0
		for {
			typ, p, err := readFrame(a)
			if err != nil {
				b2.Close()
				return
			}
			if typ == frameData {
				if n++; cutSent > 0 && n >= cutSent {
					cut()
					return
				}
				l.mu.Lock()
				l.sent += int64(len(p))
				l.mu.Unlock()
			}
			if writeFrame(b2, typ, p) != nil {
				return
			}
			if typ == frameData && l.onSent != nil {
				l.onSent(n)
			}
		}
	}()
	go func() { // target to transfer
		defer wg.Done()
		n := 0
		for {
			typ, p, err := readFrame(b2)
			if err != nil {
				a.Close()
				return
			}
			if typ == frameData {
				if n++; cutRead > 0 && n >= cutRead {
					cut()
					return
				}
			}
			if writeFrame(a, typ, p) != nil {
				return
			}
			if typ == frameData && l.onRead != nil {
				l.onRead(n)
			}
		}
	}()
	wg.Wait()
}

// wait returns when the target has finished every operation of the link, so that what it left on
// disk is complete.
func (l *link) wait() { l.served.Wait() }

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

func pushFile(t *testing.T, ctx context.Context, tr *transfer, local, remote string, parallel int) (TransferOutput, error) {
	t.Helper()
	_, out, err := tr.push(ctx, nil, TransferInput{LocalPath: local, RemotePath: remote, Parallel: parallel})
	return out, err
}

func pullFile(t *testing.T, ctx context.Context, tr *transfer, remote, local string, parallel int) (TransferOutput, error) {
	t.Helper()
	_, out, err := tr.pull(ctx, nil, TransferInput{LocalPath: local, RemotePath: remote, Parallel: parallel})
	return out, err
}
