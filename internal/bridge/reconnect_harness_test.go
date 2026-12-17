package bridge

import (
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/server"
	xfer "github.com/hondarer/backscratcher-mcp/internal/transfer"
)

// cutTarget is a backscratcher target started in this process for every connection, whose
// connection a test can cut. Each Redial starts a new target, as a new ssh command starts a new
// backscratcher.
type cutTarget struct {
	t             *testing.T
	local, remote bool // permitted forward directions
	proxy, dns    bool
	tweak         func(conn int, cfg *config.Config)
	failDials     atomic.Int32 // the next dials fail
	gate          atomic.Pointer[chan struct{}]
	dials         atomic.Int32
	mu            sync.Mutex
	conns         []*cutConn
	startedConns  int
	proxyTargets  []*clientproxy.Target
}

// cutConn is one connection to a started target.
type cutConn struct {
	stream  *cutStream
	forward *forward.Target
	cancel  context.CancelFunc
	done    chan struct{}
}

// cutStream is a byte stream that a test can close from outside.
type cutStream struct{ io.ReadWriteCloser }

func newCutTarget(t *testing.T) *cutTarget { return &cutTarget{t: t} }

// Redial is the Options.Redial of a bridge against this target.
func (f *cutTarget) Redial() mcp.Transport { return &cutTransport{f: f} }

// holdDials makes the next dials wait until the returned function is called.
func (f *cutTarget) holdDials() (release func()) {
	g := make(chan struct{})
	f.gate.Store(&g)
	var once sync.Once
	return func() { once.Do(func() { f.gate.Store(nil); close(g) }) }
}

// cut breaks the current connection, as when ssh dies. The old target's forward listeners go with it.
func (f *cutTarget) cut() {
	f.mu.Lock()
	c := f.conns[len(f.conns)-1]
	f.mu.Unlock()
	c.stream.Close()
	if c.forward != nil {
		c.forward.Close()
	}
	c.cancel()
	<-c.done
}

// currentProxy returns the client proxy of the newest target.
func (f *cutTarget) currentProxy() *clientproxy.Target {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.proxyTargets[len(f.proxyTargets)-1]
}

func (f *cutTarget) connections() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.conns)
}

type cutTransport struct{ f *cutTarget }

// OpenStream starts a target and returns the stream to it, once the dials are not held or failing.
func (tr *cutTransport) OpenStream(ctx context.Context) (io.ReadWriteCloser, error) {
	f := tr.f
	f.dials.Add(1)
	if g := f.gate.Load(); g != nil {
		select {
		case <-*g:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if f.failDials.Add(-1) >= 0 {
		return nil, errors.New("fake ssh: connection refused")
	}
	f.failDials.Store(0)

	f.mu.Lock()
	n := f.startedConns
	f.startedConns++
	f.mu.Unlock()
	cfg := config.Default()
	cfg.LogFile = ""
	if f.tweak != nil {
		f.tweak(n, &cfg)
	}
	al, _ := audit.Open("")
	var pt *clientproxy.Target
	if f.proxy {
		var err error
		if pt, err = clientproxy.NewTarget(); err != nil {
			return nil, err
		}
		cfg.PermitProxy = true
	}
	pol, err := server.NewPolicy(cfg, pt, al)
	if err != nil {
		return nil, err
	}
	sess := server.Session{Policy: pol, Audit: al, Transfer: xfer.NewTarget(xfer.TargetOptions{Policy: pol, Audit: al}), Proxy: pt}
	var to channel.Options
	sess.Transfer.Register(&to)
	to.NoCompress = cfg.NoCompress
	conn := &cutConn{done: make(chan struct{})}
	if f.local || f.remote {
		conn.forward = forward.NewTarget(forward.TargetOptions{Local: f.local, Remote: f.remote, Policy: pol, Audit: al})
		sess.Forward = conn.forward
		conn.forward.Register(&to)
	}
	if pt != nil {
		pt.Register(&to)
	}
	if f.dns {
		to.Enable(channel.RemoteDNS)
	}
	srv, stop := server.New(cfg, sess)
	rs, rc := channel.NewPipeTransports()
	ctx, cancel := context.WithCancel(context.Background())
	conn.cancel = cancel
	go func() {
		srv.Run(ctx, channel.Target(rs, to))
		stop()
		if pt != nil {
			pt.Close()
		}
		close(conn.done)
	}()
	s, err := rc.(channel.StreamTransport).OpenStream(ctx)
	if err != nil {
		cancel()
		return nil, err
	}
	conn.stream = &cutStream{s}
	f.mu.Lock()
	f.conns = append(f.conns, conn)
	if pt != nil {
		f.proxyTargets = append(f.proxyTargets, pt)
	}
	f.mu.Unlock()
	f.t.Cleanup(func() {
		conn.stream.Close()
		if conn.forward != nil {
			conn.forward.Close()
		}
		cancel()
		<-conn.done
	})
	return conn.stream, nil
}

// Connect is never used: every bridge against a cutTarget has a channel (transfers are on).
func (tr *cutTransport) Connect(context.Context) (mcp.Connection, error) {
	return nil, errors.New("cutTransport carries the channel only")
}

// startRelay opens a relay against f and connects one local client to it. The relay is closed
// when the test ends. opt.Redial is set to f.Redial.
func startRelay(t *testing.T, f *cutTarget, opt Options, local Local, copts *mcp.ClientOptions) (*mcp.ClientSession, *Relay) {
	t.Helper()
	opt.Redial = f.Redial
	ctx, cancel := context.WithCancel(context.Background())
	r, err := Open(ctx, opt, f.Redial(), local)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	ls, lc := mcp.NewInMemoryTransports()
	if _, err := r.Connect(ctx, ls); err != nil {
		cancel()
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "agent"}, copts).Connect(ctx, lc, nil)
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cs.Close()
		r.Close()
		cancel()
	})
	return cs, r
}

// waitUntil polls cond until it holds.
func waitUntil(t *testing.T, msg string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out: %s", msg)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// fastReconnect shortens the waits of a reconnect to the millisecond range and records them.
func fastReconnect(t *testing.T) *[]time.Duration {
	t.Helper()
	first, longest, prev := reconnectFirstWait, reconnectLongest, reconnectSleep
	waits := new([]time.Duration)
	var mu sync.Mutex
	reconnectFirstWait, reconnectLongest = time.Second, 30*time.Second
	reconnectSleep = func(ctx context.Context, d time.Duration) bool {
		mu.Lock()
		*waits = append(*waits, d)
		mu.Unlock()
		return sleep(ctx, 2*time.Millisecond)
	}
	t.Cleanup(func() { reconnectFirstWait, reconnectLongest, reconnectSleep = first, longest, prev })
	return waits
}
