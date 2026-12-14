package channel

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"
)

// limitFeatures are all the features that open streams, so that every kind can be opened from the
// side that may open it.
var limitFeatures = []string{RemoteDNS, HTTPProxy, ForwardLocal, FileTransfer}

// holdHandlers makes o accept every stream of the kinds and hold it until release closes.
func holdHandlers(o *Options, release <-chan struct{}, kinds ...string) {
	for _, kind := range kinds {
		o.Handle(kind, func(ctx context.Context, in *Incoming) {
			c, err := in.Accept()
			if err != nil {
				return
			}
			defer c.Close()
			select {
			case <-release:
			case <-ctx.Done():
			}
		})
	}
}

// limitSession negotiates a bridge and a target that hold every stream the other opens.
func limitSession(t *testing.T) (bridge, target *Conn) {
	t.Helper()
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	var bo, to Options
	bo.Features, to.Features = limitFeatures, limitFeatures
	holdHandlers(&bo, release, KindDNS, KindHTTP, KindConnect)
	holdHandlers(&to, release, KindForward, KindSOCKS, KindTransfer)
	return pair(t, bo, to)
}

// dialKind opens a stream of kind from the side that may open it.
func dialKind(ctx context.Context, bridge, target *Conn, kind string) (net.Conn, error) {
	switch kind {
	case KindForward, KindSOCKS:
		return bridge.Dial(ctx, kind, "localhost", 80, 1)
	case KindTransfer:
		return bridge.Dial(ctx, kind, "", 0, 0)
	case KindDNS:
		return target.Dial(ctx, kind, "example.com", 53, 0)
	}
	return target.Dial(ctx, kind, "example.com", 443, 0) // http, connect
}

// fill opens n streams of the kinds in turn, and fails the test on any error.
func fill(t *testing.T, bridge, target *Conn, n int, kinds ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for i := range n {
		kind := kinds[i%len(kinds)]
		if _, err := dialKind(ctx, bridge, target, kind); err != nil {
			t.Fatalf("stream %d (%s): %v", i, kind, err)
		}
	}
}

func refused(t *testing.T, bridge, target *Conn, kind string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if c, err := dialKind(ctx, bridge, target, kind); err != ErrLimit || FromPeer(err) {
		if c != nil {
			c.Close()
		}
		t.Fatalf("%s beyond the limit: %v", kind, err)
	}
}

func TestStreamLimitConstants(t *testing.T) {
	if MaxStreams != 64 || ReservedDNSStreams != 8 || MaxNonDNSStreams != 56 || MaxTransferStreams != 16 {
		t.Fatal(MaxStreams, ReservedDNSStreams, MaxNonDNSStreams, MaxTransferStreams)
	}
}

// Kinds other than DNS together fill 56 of the 64 streams, whichever side opens them.
func TestNonDNSStreamsStopAt56(t *testing.T) {
	bridge, target := limitSession(t)
	fill(t, bridge, target, MaxNonDNSStreams, KindForward, KindSOCKS, KindHTTP, KindConnect)
	for _, kind := range []string{KindForward, KindSOCKS, KindHTTP, KindConnect} {
		refused(t, bridge, target, kind)
	}
	if bridge.Active() != MaxNonDNSStreams {
		t.Fatalf("%d active streams", bridge.Active())
	}
}

// When the 56 are in use, name resolution still opens its 8 reserved streams, and no more.
func TestDNSUsesItsReservedStreams(t *testing.T) {
	bridge, target := limitSession(t)
	fill(t, bridge, target, MaxNonDNSStreams, KindForward, KindHTTP)
	fill(t, bridge, target, ReservedDNSStreams, KindDNS)
	if bridge.Active() != MaxStreams {
		t.Fatalf("%d active streams", bridge.Active())
	}
	refused(t, bridge, target, KindDNS)
	refused(t, bridge, target, KindForward)
}

// With nothing else open, name resolution may use every stream.
func TestDNSUsesFreeSharedStreams(t *testing.T) {
	bridge, target := limitSession(t)
	fill(t, bridge, target, MaxStreams, KindDNS)
	refused(t, bridge, target, KindDNS)
	refused(t, bridge, target, KindForward)
}

// A DNS stream uses a place that the others could have used: with 10 of them open, the others get 54.
func TestDNSShrinksTheSharedStreams(t *testing.T) {
	bridge, target := limitSession(t)
	fill(t, bridge, target, 10, KindDNS)
	fill(t, bridge, target, MaxStreams-10, KindForward)
	if bridge.Active() != MaxStreams {
		t.Fatalf("%d active streams", bridge.Active())
	}
	refused(t, bridge, target, KindForward)
	refused(t, bridge, target, KindDNS)
}

// File transfers take at most 16 streams and leave the rest to forwards and name resolution.
func TestTransferStreamsStopAt16(t *testing.T) {
	bridge, target := limitSession(t)
	fill(t, bridge, target, MaxTransferStreams, KindTransfer)
	refused(t, bridge, target, KindTransfer)
	fill(t, bridge, target, 1, KindForward)
	fill(t, bridge, target, 1, KindDNS)
	fill(t, bridge, target, MaxNonDNSStreams-MaxTransferStreams-1, KindForward)
	refused(t, bridge, target, KindForward)
	refused(t, bridge, target, KindTransfer)
	fill(t, bridge, target, ReservedDNSStreams-1, KindDNS)
	refused(t, bridge, target, KindDNS)
}

// Closing a stream gives its place back to the kind that was refused.
func TestStreamLimitFreesPlaces(t *testing.T) {
	bridge, target := limitSession(t)
	ctx := context.Background()
	var transfers []net.Conn
	for range MaxTransferStreams {
		c, err := bridge.Dial(ctx, KindTransfer, "", 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		transfers = append(transfers, c)
	}
	refused(t, bridge, target, KindTransfer)
	transfers[0].Close()
	deadline := time.Now().Add(5 * time.Second)
	for {
		c, err := bridge.Dial(ctx, KindTransfer, "", 0, 0)
		if err == nil {
			c.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the place was not given back: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// openResults collects the results of the opens that a peer has sent.
func openResults(t *testing.T, peer *rawPeer, n int) map[uint64]string {
	t.Helper()
	got := map[uint64]string{}
	timer := time.AfterFunc(10*time.Second, func() { peer.s.Close() })
	defer timer.Stop()
	for len(got) < n {
		f, err := peer.read()
		if err != nil {
			t.Fatalf("after %d results: %v", len(got), err)
		}
		if f.typ == frameOpenResult {
			fr, _ := decodeJSON(f)
			got[f.id] = fr.Error
		}
	}
	return got
}

// The side that accepts streams applies the same limits as the side that opens them: the bridge
// refuses the open of the target beyond its limit with a limit result and reports it.
func TestBridgeAcceptorEnforcesLimits(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	var bo Options
	bo.Features = []string{ForwardRemote, RemoteDNS}
	holdHandlers(&bo, release, KindForward, KindDNS)
	bo.Setup = func(ctx context.Context, c *Conn) error { _, err := c.Listen(ctx, 1, "127.0.0.1", 0); return err }
	var mu sync.Mutex
	var reports []string
	bo.OnReport(func(kind, side string, f Frame) {
		mu.Lock()
		reports = append(reports, kind+"/"+side)
		mu.Unlock()
	})
	c, peer := fakeTarget(t, bo, []string{ForwardRemote, RemoteDNS})
	open := func(id uint64, kind string) {
		f := Frame{ID: id, Kind: kind}
		if kind == KindDNS {
			f.Host, f.Port = "example.com", 53
		} else {
			f.Forward = 1
		}
		if err := peer.write("open", f); err != nil {
			t.Fatal(err)
		}
	}
	id := uint64(0)
	next := func() uint64 { id += 2; return id }
	var forwardIDs []uint64
	for range MaxNonDNSStreams {
		forwardIDs = append(forwardIDs, next())
		open(forwardIDs[len(forwardIDs)-1], KindForward)
	}
	over := next()
	open(over, KindForward)
	var dnsIDs []uint64
	for range ReservedDNSStreams {
		dnsIDs = append(dnsIDs, next())
		open(dnsIDs[len(dnsIDs)-1], KindDNS)
	}
	dnsOver := next()
	open(dnsOver, KindDNS)
	got := openResults(t, peer, MaxNonDNSStreams+1+ReservedDNSStreams+1)
	for _, id := range forwardIDs {
		if got[id] != "" {
			t.Errorf("stream %d: %q", id, got[id])
		}
	}
	for _, id := range dnsIDs {
		if got[id] != "" {
			t.Errorf("DNS stream %d: %q", id, got[id])
		}
	}
	if got[over] != CodeLimit || got[dnsOver] != CodeLimit {
		t.Errorf("beyond the limit: %q and %q", got[over], got[dnsOver])
	}
	select {
	case <-c.Done():
		t.Fatal("the session closed")
	default:
	}
	mu.Lock()
	defer mu.Unlock()
	if len(reports) != 2 || reports[0] != "limit/bridge" {
		t.Errorf("reports %v", reports)
	}
	if c.Active() != MaxStreams {
		t.Errorf("%d active streams", c.Active())
	}
}

// rawBridge negotiates a real target with a bridge that the test drives by hand.
func rawBridge(t *testing.T, to Options) (*Conn, *rawPeer) {
	t.Helper()
	peer, errs, conns := connectTargetFrom(t, to)
	if err := peer.hello(Frame{Version: version, Features: to.Features}); err != nil {
		t.Fatal(err)
	}
	if _, err := peer.readHello(); err != nil {
		t.Fatal(err)
	}
	answered := make(chan struct{})
	go func() {
		peer.read() // ready
		close(answered)
	}()
	peer.writeFrame(frame{typ: frameReady})
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
	<-answered
	c := (<-conns).(*Conn)
	t.Cleanup(func() { c.Close() })
	return c, peer
}

// The target applies the transfer limit to the opens of the bridge, and keeps room for the rest.
func TestTargetAcceptorEnforcesLimits(t *testing.T) {
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	var to Options
	to.Features = []string{ForwardLocal, FileTransfer}
	holdHandlers(&to, release, KindForward, KindTransfer)
	c, peer := rawBridge(t, to)
	var ids []uint64
	next := func() uint64 { n := uint64(2*len(ids) + 1); ids = append(ids, n); return n }
	for range MaxTransferStreams + 1 {
		peer.write("open", Frame{ID: next(), Kind: KindTransfer})
	}
	forward := next()
	peer.write("open", Frame{ID: forward, Kind: KindForward, Host: "localhost", Port: 80, Forward: 1})
	got := openResults(t, peer, MaxTransferStreams+2)
	for i, id := range ids[:MaxTransferStreams] {
		if got[id] != "" {
			t.Errorf("transfer %d: %q", i, got[id])
		}
	}
	if got[ids[MaxTransferStreams]] != CodeLimit {
		t.Errorf("17th transfer: %q", got[ids[MaxTransferStreams]])
	}
	if got[forward] != "" {
		t.Errorf("forward after the transfer limit: %q", got[forward])
	}
	select {
	case <-c.Done():
		t.Fatal("the session closed")
	default:
	}
}

// Closing an idle stream at MaxTransferStreams and immediately opening another must never collide
// with the peer's limit: close is queued before the local slot is freed, and an empty peer stream
// frees its slot synchronously when close arrives.
func TestCloseAndImmediateReopenAtTransferLimit(t *testing.T) {
	bridge, _ := limitSession(t)
	ctx := context.Background()
	conns := make([]net.Conn, MaxTransferStreams)
	for i := range conns {
		c, err := bridge.Dial(ctx, KindTransfer, "", 0, 0)
		if err != nil {
			t.Fatalf("initial %d: %v", i, err)
		}
		conns[i] = c
	}
	t.Cleanup(func() {
		for _, c := range conns {
			if c != nil {
				c.Close()
			}
		}
	})
	for i := range 200 {
		slot := i % MaxTransferStreams
		conns[slot].Close()
		c, err := bridge.Dial(ctx, KindTransfer, "", 0, 0)
		if err != nil {
			t.Fatalf("reopen %d: %v", i, err)
		}
		conns[slot] = c
	}
}
