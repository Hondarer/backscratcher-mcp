package channel

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// flightPair negotiates a bridge with the in-flight limit set and a target that reads nothing until
// the test calls drain.
func flightPair(t *testing.T, limit int, stall time.Duration) (bridge, target *Conn, drain func() <-chan jsonrpc.Message) {
	t.Helper()
	a, b := NewPipeTransports()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	var tc mcp.Connection
	var te error
	done := make(chan struct{})
	go func() {
		tc, te = Target(a, Options{Features: []string{ForwardLocal}, inFlight: limit}).Connect(ctx)
		close(done)
	}()
	bc, be := Client(b, Options{Features: []string{ForwardLocal}, inFlight: limit, stall: stall}).Connect(ctx)
	<-done
	if be != nil || te != nil {
		t.Fatalf("negotiation: bridge %v, target %v", be, te)
	}
	t.Cleanup(func() { bc.Close(); tc.Close() })
	drain = func() <-chan jsonrpc.Message {
		out := make(chan jsonrpc.Message, 1024)
		go func() {
			defer close(out)
			for {
				m, err := tc.Read(ctx)
				if err != nil {
					return
				}
				out <- m
			}
		}()
		return out
	}
	return bc.(*Conn), tc.(*Conn), drain
}

func numbered(i, size int) jsonrpc.Message {
	params, _ := json.Marshal(fmt.Sprintf("%06d:%s", i, strings.Repeat("x", size)))
	return &jsonrpc.Request{Method: "test/n", Params: params}
}

func number(t *testing.T, m jsonrpc.Message) int {
	t.Helper()
	var s string
	if err := json.Unmarshal(m.(*jsonrpc.Request).Params, &s); err != nil {
		t.Fatal(err)
	}
	var n int
	fmt.Sscanf(s, "%d:", &n)
	return n
}

// The writer stops at the in-flight limit while the peer does not read, and goes on when it does.
func TestWriterWaitsForAcks(t *testing.T) {
	const total = 200
	bridge, _, drain := flightPair(t, 64<<10, 0)
	var written atomic.Int64
	go func() {
		for i := range total {
			if bridge.Write(context.Background(), numbered(i, 8<<10)) != nil {
				return
			}
			written.Add(1)
		}
	}()
	var stuck int64
	for range 50 {
		time.Sleep(20 * time.Millisecond)
		if n := written.Load(); n == stuck && n > 0 {
			break
		} else {
			stuck = n
		}
	}
	// The target holds 16 messages in its queue and one in its reader; the writer may be 64 KiB
	// (about 8 messages) ahead of what the target acked.
	if stuck >= 40 || stuck < 8 {
		t.Fatalf("%d of %d messages written while the peer read nothing", stuck, total)
	}
	got := drain()
	for want := range total {
		select {
		case m := <-got:
			if n := number(t, m); n != want {
				t.Fatalf("message %d arrived as %d", want, n)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("message %d did not arrive", want)
		}
	}
}

// A message larger than the limit is written in parts that stay within the limit, and arrives
// whole and in order beside small messages.
func TestLargeMessageInParts(t *testing.T) {
	const limit = 64 << 10
	bridge, _, drain := flightPair(t, limit, 0)
	got := drain()
	var peak atomic.Int64
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			bridge.flightMu.Lock()
			peak.Store(max(peak.Load(), int64(bridge.flightBytes)))
			bridge.flightMu.Unlock()
		}
	}()
	// Characters that JSON escapes or encodes in several bytes, so that parts must split on
	// character boundaries and the escapes must survive.
	text := strings.Repeat(`a"b\c<d>&é世🙂`+"\n\t\x01", 40<<10)
	big := func(i int) jsonrpc.Message {
		params, _ := json.Marshal(fmt.Sprintf("%06d:%s", i, text))
		return &jsonrpc.Request{Method: "test/n", Params: params}
	}
	order := []int{0, 1, 2, 3}
	go func() {
		for _, i := range order {
			if i%2 == 0 {
				bridge.Write(context.Background(), big(i))
			} else {
				bridge.Write(context.Background(), numbered(i, 10))
			}
		}
	}()
	for _, want := range order {
		select {
		case m := <-got:
			if n := number(t, m); n != want {
				t.Fatalf("expected message %d, got %d", want, n)
			}
			if want%2 == 0 {
				var s string
				json.Unmarshal(m.(*jsonrpc.Request).Params, &s)
				if s[7:] != text {
					t.Fatalf("message %d was corrupted", want)
				}
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("message %d did not arrive", want)
		}
	}
	if p := peak.Load(); p > limit+3*frameSize {
		t.Errorf("%d bytes in flight with a limit of %d", p, limit)
	}
}

// When the peer stops acking, the stall watch ends the session; acks that keep coming, however
// slowly, keep it alive.
func TestStallWatchWithoutAcks(t *testing.T) {
	const stall = 300 * time.Millisecond
	bridge, _, drain := flightPair(t, 64<<10, stall)
	go func() {
		for i := 0; ; i++ {
			if bridge.Write(context.Background(), numbered(i, 8<<10)) != nil {
				return
			}
		}
	}()
	start := time.Now()
	select {
	case <-bridge.Done():
		if elapsed := time.Since(start); elapsed < stall {
			t.Fatalf("the session ended after %v, before the %v stall limit", elapsed, stall)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the writer waited for acks that never came without ending the session")
	}
	_ = drain
}

func TestSlowAcksKeepSession(t *testing.T) {
	// The stall limit is well above the 50 ms between acks, so that a pause of the scheduler under
	// load is not taken for a stall; the test runs for more than twice the limit.
	const stall = 1500 * time.Millisecond
	bridge, _, drain := flightPair(t, 64<<10, stall)
	got := drain()
	go func() {
		for i := 0; ; i++ {
			if bridge.Write(context.Background(), numbered(i, 8<<10)) != nil {
				return
			}
		}
	}()
	// The reader takes a message every 50 ms: the writer waits for acks most of the time, and
	// they arrive at least every few messages.
	deadline := time.After(4 * time.Second)
	for {
		select {
		case <-got:
			time.Sleep(50 * time.Millisecond)
		case <-bridge.Done():
			t.Fatal("a slow but live peer ended the session")
		case <-deadline:
			return
		}
	}
}

func TestInvalidAck(t *testing.T) {
	c := newConn(context.Background(), nil, nil, Options{}, true)
	if err := c.flightAck(1); err == nil {
		t.Error("an ack of a message never sent was accepted")
	}
	c.flightAdd(100)
	c.flightAdd(100)
	if err := c.flightAck(2); err != nil || c.flightBytes != 0 {
		t.Errorf("ack of all: %v, %d bytes left", err, c.flightBytes)
	}
	if err := c.flightAck(1); err == nil {
		t.Error("an ack that went back was accepted")
	}
}
