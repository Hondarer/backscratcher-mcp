package channel

import (
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// blackhole is a transport whose stream can be cut silently: writes are dropped and what arrives is
// discarded, as on a half-open connection.
type blackhole struct {
	mcp.Transport
	cut atomic.Bool
}

func (b *blackhole) OpenStream(ctx context.Context) (io.ReadWriteCloser, error) {
	s, err := openStream(ctx, b.Transport)
	if err != nil {
		return nil, err
	}
	return &blackholeStream{ReadWriteCloser: s, b: b}, nil
}

type blackholeStream struct {
	io.ReadWriteCloser
	b *blackhole
}

func (s *blackholeStream) Read(p []byte) (int, error) {
	for {
		n, err := s.ReadWriteCloser.Read(p)
		if err != nil || !s.b.cut.Load() {
			return n, err
		}
	}
}

func (s *blackholeStream) Write(p []byte) (int, error) {
	if s.b.cut.Load() {
		return len(p), nil
	}
	return s.ReadWriteCloser.Write(p)
}

// keepalivePair negotiates a bridge with the options and a target, over a link that can be cut.
func keepalivePair(t *testing.T, bridgeOpt Options) (bridge, target *Conn, link *blackhole) {
	t.Helper()
	a, b := NewPipeTransports()
	link = &blackhole{Transport: b}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	var tc mcp.Connection
	var te error
	done := make(chan struct{})
	go func() { tc, te = Target(a, Options{Features: []string{ForwardLocal}}).Connect(ctx); close(done) }()
	bridgeOpt.Features = []string{ForwardLocal}
	bc, be := Client(link, bridgeOpt).Connect(ctx)
	<-done
	if be != nil || te != nil {
		t.Fatalf("negotiation: bridge %v, target %v", be, te)
	}
	t.Cleanup(func() { bc.Close(); tc.Close() })
	return bc.(*Conn), tc.(*Conn), link
}

func waitFor(t *testing.T, what string, d time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestKeepaliveDefaults(t *testing.T) {
	if DefaultKeepalive != 30*time.Second || DefaultKeepaliveTimeout != 30*time.Second {
		t.Fatal(DefaultKeepalive, DefaultKeepaliveTimeout)
	}
}

// An idle session is pinged every interval and the target answers each ping with a pong, so the
// session outlives several intervals and timeouts.
func TestKeepaliveKeepsAnIdleSession(t *testing.T) {
	bridge, target, _ := keepalivePair(t, Options{Keepalive: 40 * time.Millisecond, KeepaliveTimeout: 400 * time.Millisecond})
	waitFor(t, "five pings answered", 10*time.Second, func() bool { return bridge.pongs.Load() >= 5 })
	if target.pings.Load() < 5 {
		t.Errorf("the target saw %d pings", target.pings.Load())
	}
	time.Sleep(500 * time.Millisecond) // longer than the timeout
	select {
	case <-bridge.Done():
		t.Fatal("an idle session with a live peer was closed")
	case <-target.Done():
		t.Fatal("the target closed")
	default:
	}
}

// A ping carries a nonce that the pong repeats, and nonces increase.
func TestKeepaliveNonces(t *testing.T) {
	a, b := NewPipeTransports()
	peer := newRawPeer(t, a)
	go func() {
		peer.readHello()
		peer.hello(Frame{Version: version, Features: []string{ForwardLocal}})
		for {
			f, err := peer.read()
			if err != nil {
				return
			}
			switch f.typ {
			case frameReady:
				peer.write("ready", Frame{})
			case framePing:
				peer.writeFrame(frame{typ: framePong, payload: f.payload})
			}
		}
	}()
	var pings []uint64
	seen := make(chan uint64, 16)
	b = hookTransport{base: b, after: func(p []byte) {
		if len(p) == frameHeaderSize+8 && p[0] == framePing {
			select {
			case seen <- uint64(p[frameHeaderSize+7]) | uint64(p[frameHeaderSize+6])<<8:
			default:
			}
		}
	}}
	c, err := Client(b, Options{Features: []string{ForwardLocal}, Keepalive: 30 * time.Millisecond, KeepaliveTimeout: time.Second}).Connect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for len(pings) < 3 {
		select {
		case n := <-seen:
			pings = append(pings, n)
		case <-time.After(5 * time.Second):
			t.Fatalf("pings so far: %v", pings)
		}
	}
	for i, n := range pings {
		if n != uint64(i+1) {
			t.Fatalf("nonces %v", pings)
		}
	}
	waitFor(t, "pongs", 5*time.Second, func() bool { return c.(*Conn).pongs.Load() >= 3 })
}

// Frames of any kind keep the session alive, so no ping is sent while traffic arrives more often than
// the interval, and pings resume when it stops.
func TestKeepaliveRegularTrafficResetsTheTimer(t *testing.T) {
	const interval = 150 * time.Millisecond
	// A machine that stalls for an interval rightly gets a ping, so such a run is repeated.
	for range 10 {
		pings, gap := pingsDuringTraffic(t, interval)
		if pings == 0 {
			return
		}
		if gap < interval/2 {
			t.Fatalf("%d pings while traffic kept arriving, at most %v apart", pings, gap)
		}
		t.Logf("%d pings, but the traffic paused for %v; trying again", pings, gap)
	}
	t.Skip("the machine is too busy to keep traffic flowing")
}

// pingsDuringTraffic sends messages to a bridge for about four intervals. It returns the pings of the
// bridge in that time and the longest pause between two messages that arrived.
func pingsDuringTraffic(t *testing.T, interval time.Duration) (pings int64, gap time.Duration) {
	t.Helper()
	bridge, target, _ := keepalivePair(t, Options{Keepalive: interval, KeepaliveTimeout: 5 * time.Second})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	last := time.Now()
	for range 30 {
		if err := target.Write(ctx, &jsonrpc.Request{Method: "test/n"}); err != nil {
			t.Fatal(err)
		}
		if _, err := bridge.Read(ctx); err != nil {
			t.Fatal(err)
		}
		now := time.Now()
		gap, last = max(gap, now.Sub(last)), now
		time.Sleep(20 * time.Millisecond)
	}
	pings = int64(target.pings.Load())
	gap = max(gap, time.Since(last))
	waitFor(t, "pings after the traffic stopped", 5*time.Second, func() bool { return bridge.pongs.Load() >= 1 })
	return pings, gap
}

// A peer that stops answering without closing the connection ends the session after about the
// interval plus the timeout, and not before.
func TestKeepaliveClosesABlackholedPeer(t *testing.T) {
	const interval, timeout = 100 * time.Millisecond, 300 * time.Millisecond
	bridge, _, link := keepalivePair(t, Options{Keepalive: interval, KeepaliveTimeout: timeout})
	waitFor(t, "a ping answered", 5*time.Second, func() bool { return bridge.pongs.Load() >= 1 })
	link.cut.Store(true)
	start := time.Now()
	select {
	case <-bridge.Done():
		elapsed := time.Since(start)
		if elapsed < timeout {
			t.Errorf("closed after %v, before the %v timeout", elapsed, timeout)
		}
		if elapsed > interval+timeout+2*time.Second {
			t.Errorf("closed after %v", elapsed)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a blackholed peer did not end the session")
	}
}

// A zero timeout stands for the default; it must not close the session at once.
func TestKeepaliveZeroTimeoutIsTheDefault(t *testing.T) {
	bridge, _, _ := keepalivePair(t, Options{Keepalive: 30 * time.Millisecond})
	waitFor(t, "pongs", 5*time.Second, func() bool { return bridge.pongs.Load() >= 3 })
	select {
	case <-bridge.Done():
		t.Fatal("closed")
	default:
	}
}

// Keepalive 0 sends no ping, and an idle session stays open.
func TestKeepaliveDisabled(t *testing.T) {
	bridge, target, _ := keepalivePair(t, Options{KeepaliveTimeout: 20 * time.Millisecond})
	time.Sleep(400 * time.Millisecond)
	if target.pings.Load() != 0 || bridge.pongs.Load() != 0 {
		t.Fatalf("%d pings, %d pongs", target.pings.Load(), bridge.pongs.Load())
	}
	select {
	case <-bridge.Done():
		t.Fatal("an idle session closed")
	default:
	}
}

// The target never pings, whatever its options say: the keepalive belongs to the bridge.
func TestKeepaliveIsBridgeOnly(t *testing.T) {
	a, b := NewPipeTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	done := make(chan *Conn, 1)
	go func() {
		c, _ := Target(a, Options{Features: []string{ForwardLocal}, Keepalive: 10 * time.Millisecond}).Connect(ctx)
		done <- c.(*Conn)
	}()
	bridge, err := Client(b, Options{Features: []string{ForwardLocal}}).Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()
	target := <-done
	defer target.Close()
	time.Sleep(200 * time.Millisecond)
	if n := bridge.(*Conn).pings.Load(); n != 0 {
		t.Fatalf("the bridge saw %d pings", n)
	}
}

// While the writer waits for acks at the in-flight limit, pings and pongs still go out.
func TestKeepalivePassesTheInFlightGate(t *testing.T) {
	bridge, target, _ := keepalivePair(t, Options{inFlight: 8 << 10})
	go func() {
		for i := 0; ; i++ {
			if bridge.Write(context.Background(), numbered(i, 4<<10)) != nil {
				return
			}
		}
	}()
	// The target acks only after 32 KiB, so the bridge stops at its 8 KiB limit.
	waitFor(t, "the writer to be gated", 5*time.Second, bridge.gated)
	time.Sleep(50 * time.Millisecond)
	if !bridge.gated() {
		t.Fatal("the writer is not gated")
	}
	if err := bridge.sendImmediate(framePing, 77); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "a pong while gated", 5*time.Second, func() bool { return bridge.pongs.Load() == 1 })
	if !bridge.gated() {
		t.Fatal("the gate opened; the test proves nothing")
	}
	if target.pings.Load() != 1 {
		t.Fatalf("the target saw %d pings", target.pings.Load())
	}
	// And the target's pings reach the gated bridge, which answers them.
	if err := target.sendImmediate(framePing, 78); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the bridge's pong", 5*time.Second, func() bool { return target.pongs.Load() == 1 })
}
