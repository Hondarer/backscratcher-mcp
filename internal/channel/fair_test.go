package channel

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// rateWriter passes writes on at about rate bytes per second, like a slow uplink. While paused,
// writes wait.
type rateWriter struct {
	w      io.Writer
	rate   int
	paused atomic.Bool
}

func (r *rateWriter) Write(p []byte) (int, error) {
	for r.paused.Load() {
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(time.Duration(len(p)) * time.Second / time.Duration(r.rate))
	return r.w.Write(p)
}

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

// meteredPair negotiates a bridge whose writes go through a metered slow link to a target that
// counts the bytes of every stream the bridge opens and reads every MCP message.
func meteredPair(t *testing.T, rate int, stall time.Duration) (bridge *Conn, link *rateWriter, meter *Meter, received *atomic.Int64) {
	t.Helper()
	received = new(atomic.Int64)
	var targetOpt Options
	targetOpt.Features = []string{ForwardLocal}
	targetOpt.Handle(KindForward, func(ctx context.Context, in *Incoming) {
		c, err := in.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		buf := make([]byte, 32<<10)
		for {
			n, err := c.Read(buf)
			received.Add(int64(n))
			if err != nil {
				return
			}
		}
	})
	b2tR, b2tW := io.Pipe()
	t2bR, t2bW := io.Pipe()
	meter = new(Meter)
	link = &rateWriter{w: b2tW, rate: rate}
	bt := &mcp.IOTransport{Reader: t2bR, Writer: nopWriteCloser{meter.Wrap(link)}}
	tt := &mcp.IOTransport{Reader: b2tR, Writer: t2bW}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	var target mcp.Connection
	var te error
	done := make(chan struct{})
	go func() { target, te = Target(tt, targetOpt).Connect(ctx); close(done) }()
	b, be := Client(bt, Options{Features: []string{ForwardLocal}, Meter: meter, stall: stall}).Connect(ctx)
	<-done
	if be != nil || te != nil {
		t.Fatalf("negotiation: bridge %v, target %v", be, te)
	}
	go func() {
		for {
			if _, err := target.Read(ctx); err != nil {
				return
			}
		}
	}()
	t.Cleanup(func() {
		link.paused.Store(false)
		b.Close()
		target.Close()
		b2tW.Close()
		t2bW.Close()
		cancel()
	})
	return b.(*Conn), link, meter, received
}

func bigMessage(size int) jsonrpc.Message {
	params, _ := json.Marshal(strings.Repeat("x", size))
	return &jsonrpc.Request{Method: "test/big", Params: params}
}

// Large MCP messages sent all the time do not starve stream data: both share the link by bytes.
func TestMCPAndDataShareTheLink(t *testing.T) {
	bridge, _, meter, received := meteredPair(t, 8<<20, 0)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for bridge.Write(ctx, bigMessage(1<<20)) == nil {
			}
		}()
	}
	time.Sleep(200 * time.Millisecond) // the MCP queue is full before the stream starts
	c, err := bridge.Dial(ctx, KindForward, "localhost", 80, 1)
	if err != nil {
		t.Fatal(err)
	}
	chunk := make([]byte, 32<<10)
	go func() {
		for {
			if _, err := c.Write(chunk); err != nil {
				return
			}
		}
	}()
	start, base := meter.Written(), received.Load()
	time.Sleep(3 * time.Second)
	total, data := meter.Written()-start, received.Load()-base
	cancel()
	c.Close()
	wg.Wait()
	t.Logf("stream data %d of %d bytes written", data, total)
	// A fair share is about half the bytes. The race detector slows the stream's goroutines down so
	// much, and so unevenly between runs, that the share is not measured there: the data must still
	// flow, more than one flow-control window of it.
	least := total / 5
	if raceDetector {
		least = windowSize + 1
	}
	if data < least {
		t.Errorf("stream data got %d of %d bytes", data, total)
	}
}

// A write that keeps moving may take longer than the stall limit; a write that stops ends the session.
func TestWriteStallWatch(t *testing.T) {
	const stall = 300 * time.Millisecond
	bridge, link, _, _ := meteredPair(t, 2<<20, stall)
	ctx := context.Background()
	start := time.Now()
	if err := bridge.Write(ctx, bigMessage(2<<20)); err != nil { // about one second at 2 MiB/s
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed < 3*stall {
		t.Fatalf("the write took %v; it must outlast the stall limit", elapsed)
	}
	select {
	case <-bridge.Done():
		t.Fatal("a slow but moving write ended the session")
	default:
	}
	link.paused.Store(true)
	go bridge.Write(ctx, bigMessage(1<<10))
	select {
	case <-bridge.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("a stuck write did not end the session")
	}
}

// A metered writer passes writes on in pieces of at most 64 KiB and counts them.
func TestMeterSplitsWrites(t *testing.T) {
	var sizes []int
	w := writerFunc(func(p []byte) (int, error) { sizes = append(sizes, len(p)); return len(p), nil })
	m := new(Meter)
	if n, err := m.Wrap(w).Write(make([]byte, 150<<10)); n != 150<<10 || err != nil {
		t.Fatal(n, err)
	}
	if len(sizes) != 3 || sizes[0] != 64<<10 || sizes[2] != 22<<10 || m.Written() != 150<<10 || m.progressed() == 0 {
		t.Errorf("pieces %v, written %d", sizes, m.Written())
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }
