package channel

import (
	"context"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestShareOnSlowLink measures how a port-forward stream shares a slow link with file-transfer
// traffic. It is a measurement, not a check, so it runs only with BACKSCRATCHER_TEST_BANDWIDTH=1:
//
//	BACKSCRATCHER_TEST_BANDWIDTH=1 go test ./internal/channel -run TestShareOnSlowLink -v -count=1
//
// BACKSCRATCHER_TEST_BANDWIDTH_RATE (bytes per second, default 1 MiB) and
// BACKSCRATCHER_TEST_BANDWIDTH_SECONDS (default 20) change the link and the duration.
//
// transfer_push and transfer_pull open KindTransfer streams that carry raw file bytes, 4 files in
// parallel by default (subtest transfer_vs_forward): the transfer load is 4 streams, and the forward
// is one KindForward stream that writes all the time, both in the same direction over the metered
// rate-limited link. Large MCP messages (for example the output of a tool) share the link by bytes
// in the same way (subtest mcp_vs_forward): 4 writers of large MCP messages against the forward.
// The forward and transfer shares are the bytes the target read; the MCP share is the bytes of the
// messages written. The efficiency is the share of the link bytes that is stream payload (frame headers and window
// updates are the rest).
func TestShareOnSlowLink(t *testing.T) {
	if os.Getenv("BACKSCRATCHER_TEST_BANDWIDTH") != "1" {
		t.Skip("set BACKSCRATCHER_TEST_BANDWIDTH=1 to measure the share of a forward on a slow link")
	}
	rate := envInt(t, "BACKSCRATCHER_TEST_BANDWIDTH_RATE", 1<<20)
	seconds := envInt(t, "BACKSCRATCHER_TEST_BANDWIDTH_SECONDS", 20)
	const parallel = 4

	// run starts the competing load with start, the forward stream, and measures the window.
	run := func(t *testing.T, label string, start func(ctx context.Context, bridge *Conn, transferred *atomic.Int64, wg *sync.WaitGroup) (load func() int64)) {
		bridge, _, meter, received, transferred := meteredPairKinds(t, rate, 0)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var wg sync.WaitGroup
		load := start(ctx, bridge, transferred, &wg)
		c, err := bridge.Dial(ctx, KindForward, "localhost", 80, 1)
		if err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			chunk := make([]byte, 32<<10)
			for {
				if _, err := c.Write(chunk); err != nil {
					return
				}
			}
		}()
		time.Sleep(2 * time.Second) // warm-up: both loads are queued before the measurement starts
		link0, load0, data0 := meter.Written(), load(), received.Load()
		time.Sleep(time.Duration(seconds) * time.Second)
		link, loaded, data := meter.Written()-link0, load()-load0, received.Load()-data0
		cancel()
		c.Close()
		wg.Wait()
		// An MCP message counts when its write returns, so up to parallel messages are in flight at
		// each end of the window; the MCP share is accurate to about that much.
		t.Logf("share: rate=%d seconds=%d link=%d forward=%.1f%% %s=%.1f%% efficiency=%.1f%% fwdbytes=%d %sbytes=%d parallel=%d",
			rate, seconds, link, float64(data)/float64(link)*100, label, float64(loaded)/float64(link)*100,
			float64(data+loaded)/float64(link)*100, data, label, loaded, parallel)
	}

	t.Run("transfer_vs_forward", func(t *testing.T) {
		run(t, "transfer", func(ctx context.Context, bridge *Conn, transferred *atomic.Int64, wg *sync.WaitGroup) func() int64 {
			for range parallel {
				c, err := bridge.Dial(ctx, KindTransfer, "", 0, 0)
				if err != nil {
					t.Fatal(err)
				}
				context.AfterFunc(ctx, func() { c.Close() }) // a write on a stream ends when the stream closes
				wg.Add(1)
				go func() {
					defer wg.Done()
					chunk := make([]byte, 256<<10) // the chunk of transfer_push
					for {
						if _, err := c.Write(chunk); err != nil {
							return
						}
					}
				}()
			}
			return transferred.Load // what the target read of the file data
		})
	})

	t.Run("mcp_vs_forward", func(t *testing.T) {
		run(t, "mcp", func(ctx context.Context, bridge *Conn, _ *atomic.Int64, wg *sync.WaitGroup) func() int64 {
			const msgSize = 1 << 20
			var sent atomic.Int64 // bytes of the MCP messages written
			for range parallel {
				wg.Add(1)
				go func() {
					defer wg.Done()
					msg := bigMessage(msgSize)
					for bridge.Write(ctx, msg) == nil {
						sent.Add(msgSize)
					}
				}()
			}
			return sent.Load
		})
	})
}

func envInt(t *testing.T, name string, def int) int {
	t.Helper()
	s := os.Getenv(name)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		t.Fatalf("%s must be a positive integer: %q", name, s)
	}
	return n
}
