package channel

import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// slowTransport delays every write of its connection, like a saturated uplink.
type slowTransport struct {
	mcp.Transport
	delay   time.Duration
	windows *atomic.Int64
	hold    func() // if set, runs before each window frame is written
}

func (t slowTransport) Connect(ctx context.Context) (mcp.Connection, error) {
	c, err := t.Transport.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return slowConn{c, t.delay, t.windows, t.hold}, nil
}

type slowConn struct {
	mcp.Connection
	delay   time.Duration
	windows *atomic.Int64 // counts the window frames written
	hold    func()
}

func (c slowConn) Write(ctx context.Context, m jsonrpc.Message) error {
	time.Sleep(c.delay)
	if r, ok := m.(*jsonrpc.Request); ok && r.Method == prefix+"window" {
		if c.hold != nil {
			c.hold()
		}
		if c.windows != nil {
			c.windows.Add(1)
		}
	}
	return c.Connection.Write(ctx, m)
}

// slowPair negotiates a bridge whose writes are delayed and a target that streams data to every
// stream the bridge opens, until the stream is closed. hold, if set, runs before the bridge writes
// each window frame.
func slowPair(t *testing.T, delay time.Duration, windows *atomic.Int64, hold func(), total int) (*Conn, *Conn) {
	t.Helper()
	var targetOpt Options
	targetOpt.Features = []string{ForwardLocal}
	chunk := make([]byte, 32<<10)
	targetOpt.Handle(KindForward, func(ctx context.Context, in *Incoming) {
		c, err := in.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		for sent := 0; total == 0 || sent < total; sent += len(chunk) {
			if _, err := c.Write(chunk); err != nil {
				return
			}
		}
		CloseWrite(c)
		io.Copy(io.Discard, c) // until the bridge closes the stream
	})
	a, b := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	var target mcp.Connection
	var te error
	done := make(chan struct{})
	go func() { target, te = Target(a, targetOpt).Connect(ctx); close(done) }()
	bridge, be := Client(slowTransport{b, delay, windows, hold}, Options{Features: []string{ForwardLocal}}).Connect(ctx)
	<-done
	if be != nil || te != nil {
		t.Fatalf("negotiation: bridge %v, target %v", be, te)
	}
	t.Cleanup(func() { bridge.Close(); target.Close() })
	return bridge.(*Conn), target.(*Conn)
}

// Closing many receiving streams while the uplink is saturated must not end the session: the close
// frames wait for their turn instead of failing on a full queue.
func TestCloseUnderLoadKeepsTheSession(t *testing.T) {
	bridge, _ := slowPair(t, 20*time.Millisecond, nil, nil, 0)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	conns := make([]net.Conn, 48)
	var readers sync.WaitGroup
	for i := range conns {
		c, err := bridge.Dial(ctx, KindForward, "localhost", 80, 1)
		if err != nil {
			t.Fatal(i, err)
		}
		conns[i] = c
		readers.Add(1)
		go func() { defer readers.Done(); io.Copy(io.Discard, c) }()
	}
	time.Sleep(time.Second) // let every stream receive and queue window updates
	for i, c := range conns {
		if err := c.Close(); err != nil {
			t.Fatalf("close %d: %v", i, err)
		}
	}
	readers.Wait()
	select {
	case <-bridge.Done():
		t.Fatal("the session ended")
	case <-time.After(500 * time.Millisecond):
	}
	// The session still carries new streams.
	c, err := bridge.Dial(ctx, KindForward, "localhost", 80, 1)
	if err != nil {
		t.Fatalf("dial after closing: %v", err)
	}
	c.Close()
}

// Window credit gathered while the writer is busy goes out as one frame per stream, and transfers on
// many receiving streams still complete.
func TestWindowUpdatesAreCoalesced(t *testing.T) {
	const streams, total = 16, 1 << 20
	var windows atomic.Int64
	// The 2 ms write delay alone does not keep the writer busy when the target sends one frame in
	// more than 2 ms (race detector, loaded CPU): each window frame then leaves before the next
	// credit of its stream, and nothing is left to coalesce. Once every stream is open, the first
	// window frame waits until all but one stream have gathered a full window of credit
	// (or 10 s pass, well below writeStall).
	var bridge *Conn
	var armed atomic.Bool
	var held sync.Once
	hold := func() {
		if !armed.Load() {
			return
		}
		held.Do(func() {
			for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
				full := 0
				bridge.ctlMu.Lock()
				for _, s := range bridge.windows {
					if s.pendingWindow >= windowSize {
						full++
					}
				}
				bridge.ctlMu.Unlock()
				if full >= streams-1 {
					return
				}
			}
			t.Log("window credit did not gather within 10s")
		})
	}
	bridge, _ = slowPair(t, 2*time.Millisecond, &windows, hold, total)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var wg sync.WaitGroup
	errs := make(chan error, streams)
	for range streams {
		c, err := bridge.Dial(ctx, KindForward, "localhost", 80, 1)
		if err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer c.Close()
			c.SetReadDeadline(time.Now().Add(time.Minute))
			if n, err := io.Copy(io.Discard, c); err != nil || n != total {
				errs <- fmt.Errorf("received %d of %d bytes: %v", n, total, err)
			}
		}()
	}
	armed.Store(true)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	// Without coalescing, every data frame read (16 KiB) returns its own window frame.
	if frames := int64(streams * total / frameSize); windows.Load() >= frames {
		t.Errorf("%d window frames for %d data frames", windows.Load(), frames)
	}
	t.Logf("%d window frames for %d data frames", windows.Load(), streams*total/frameSize)
}
