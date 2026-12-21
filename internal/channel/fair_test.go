package channel

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// rateWriter passes writes on at about rate bytes per second, like a slow uplink.
type rateWriter struct {
	w      io.Writer
	rate   int
	paused atomic.Bool
	done   <-chan struct{} // releases both delayed and paused writes at test cleanup
}

func (r *rateWriter) Write(p []byte) (int, error) {
	var ready <-chan time.Time
	if !r.paused.Load() {
		ready = time.After(time.Duration(len(p)) * time.Second / time.Duration(r.rate))
	}
	select {
	case <-ready:
		return r.w.Write(p)
	case <-r.done:
		return 0, io.ErrClosedPipe
	}
}

// bufferedWriter holds up to size bytes between its writer and w, then blocks the writer.
type bufferedWriter struct {
	w    io.Writer
	size int
	done <-chan struct{}
	mu   sync.Mutex
	cond *sync.Cond
	q    [][]byte
	n    int
}

func newBufferedWriter(w io.Writer, size int, done <-chan struct{}) *bufferedWriter {
	b := &bufferedWriter{w: w, size: size, done: done}
	b.cond = sync.NewCond(&b.mu)
	go func() {
		<-done
		b.mu.Lock()
		b.cond.Broadcast()
		b.mu.Unlock()
	}()
	go b.drain()
	return b
}

func (b *bufferedWriter) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for b.n > 0 && b.n+len(p) > b.size {
		select {
		case <-b.done:
			return 0, io.ErrClosedPipe
		default:
		}
		b.cond.Wait()
	}
	b.q = append(b.q, append([]byte(nil), p...))
	b.n += len(p)
	b.cond.Broadcast()
	return len(p), nil
}

func (b *bufferedWriter) drain() {
	for {
		b.mu.Lock()
		for len(b.q) == 0 {
			select {
			case <-b.done:
				b.mu.Unlock()
				return
			default:
			}
			b.cond.Wait()
		}
		p := b.q[0]
		b.mu.Unlock()
		_, err := b.w.Write(p)
		b.mu.Lock()
		b.q, b.n = b.q[1:], b.n-len(p)
		b.cond.Broadcast()
		b.mu.Unlock()
		if err != nil {
			return
		}
	}
}

// meteredPair negotiates a bridge whose writes go through a metered slow link to a target that
// counts the bytes of every stream the bridge opens and reads every MCP message.
func meteredPair(t *testing.T, rate int, stall time.Duration) (bridge *Conn, link *rateWriter, meter *Meter, received *atomic.Int64) {
	t.Helper()
	bridge, link, meter, received, _ = meteredPairKinds(t, rate, stall)
	return
}

// meteredPairKinds is meteredPair with a counter of the frame payloads that the bridge writes, by
// kind. The counter sits directly under the meter, so both count the same bytes.
func meteredPairKinds(t *testing.T, rate int, stall time.Duration) (bridge *Conn, link *rateWriter, meter *Meter, received *atomic.Int64, wire *wireCounter) {
	t.Helper()
	received = new(atomic.Int64)
	var targetOpt Options
	targetOpt.Features = []string{ForwardLocal, FileTransfer}
	count := func(total *atomic.Int64) func(context.Context, *Incoming) {
		return func(ctx context.Context, in *Incoming) {
			c, err := in.Accept()
			if err != nil {
				return
			}
			defer c.Close()
			buf := make([]byte, 32<<10)
			for {
				n, err := c.Read(buf)
				total.Add(int64(n))
				if err != nil {
					return
				}
			}
		}
	}
	targetOpt.Handle(KindForward, count(received))
	targetOpt.Handle(KindTransfer, count(new(atomic.Int64)))
	b2tR, b2tW := io.Pipe()
	t2bR, t2bW := io.Pipe()
	meter = new(Meter)
	link = &rateWriter{w: b2tW, rate: rate, done: t.Context().Done()}
	// Measurements only: BACKSCRATCHER_TEST_BANDWIDTH_BUFFER (bytes) puts a buffer between the meter
	// and the link, like the ssh pipe and socket buffers, and BACKSCRATCHER_TEST_BANDWIDTH_LIMIT
	// (bytes) sets the in-flight limit on both ends.
	var linkW io.Writer = link
	if n, _ := strconv.Atoi(os.Getenv("BACKSCRATCHER_TEST_BANDWIDTH_BUFFER")); n > 0 {
		linkW = newBufferedWriter(link, n, t.Context().Done())
	}
	limit, _ := strconv.Atoi(os.Getenv("BACKSCRATCHER_TEST_BANDWIDTH_LIMIT"))
	targetOpt.inFlight = limit
	wire = newWireCounter(linkW)
	bt := &mcp.IOTransport{Reader: t2bR, Writer: nopWriteCloser{meter.Wrap(wire)}}
	tt := &mcp.IOTransport{Reader: b2tR, Writer: t2bW}
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	var target mcp.Connection
	var te error
	done := make(chan struct{})
	go func() { target, te = Target(tt, targetOpt).Connect(ctx); close(done) }()
	b, be := Client(bt, Options{Features: []string{ForwardLocal, FileTransfer}, Meter: meter, stall: stall, inFlight: limit}).Connect(ctx)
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
		b.Close()
		target.Close()
		b2tW.Close()
		t2bW.Close()
		cancel()
	})
	return b.(*Conn), link, meter, received, wire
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
	// Only link delays should advance the stall watch. Under load even encoding the
	// message or scheduling the next chunk can take longer than the stall limit.
	synctest.Test(t, func(t *testing.T) {
		const stall = 300 * time.Millisecond
		bridge, link, meter, _ := meteredPair(t, 2<<20, stall)
		ctx := context.Background()
		msg := bigMessage(2 << 20)
		start := time.Now()
		before := meter.Written()
		if err := bridge.Write(ctx, msg); err != nil { // about one second at 2 MiB/s
			t.Fatalf("moving write after %v and %d bytes: %v", time.Since(start), meter.Written()-before, err)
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
		start = time.Now()
		go bridge.Write(ctx, bigMessage(1<<10))
		select {
		case <-bridge.Done():
			if elapsed := time.Since(start); elapsed < stall {
				t.Fatalf("stuck write ended the session after %v, before the %v stall limit", elapsed, stall)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("a stuck write did not end the session")
		}
	})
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
