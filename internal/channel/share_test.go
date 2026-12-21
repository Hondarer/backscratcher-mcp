package channel

import (
	"context"
	"os"
	"strconv"
	"sync"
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
// The shares are the payload bytes of the frames written to the link, by kind, as part of all bytes
// written to it (see wireCounter). Both are counted at the same point and moment, so the shares add
// up to the efficiency, which is at most 100%; frame headers and the other frames are the rest.
func TestShareOnSlowLink(t *testing.T) {
	if os.Getenv("BACKSCRATCHER_TEST_BANDWIDTH") != "1" {
		t.Skip("set BACKSCRATCHER_TEST_BANDWIDTH=1 to measure the share of a forward on a slow link")
	}
	rate := envInt(t, "BACKSCRATCHER_TEST_BANDWIDTH_RATE", 1<<20)
	seconds := envInt(t, "BACKSCRATCHER_TEST_BANDWIDTH_SECONDS", 20)
	const parallel = 4

	// run starts the competing load with start, the forward stream, and measures the window. load
	// picks the bytes of the competing load.
	run := func(t *testing.T, label string, load func(wireCounts) int64, start func(ctx context.Context, bridge *Conn, wg *sync.WaitGroup)) {
		bridge, _, _, _, wire := meteredPairKinds(t, rate, 0)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var wg sync.WaitGroup
		start(ctx, bridge, &wg)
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
		before, _ := wire.counts()
		time.Sleep(time.Duration(seconds) * time.Second)
		after, err := wire.counts()
		cancel()
		c.Close()
		wg.Wait()
		if err != nil {
			t.Fatalf("counting the frames on the link: %v", err)
		}
		n := after.sub(before)
		loaded := load(n)
		share := func(bytes int64) float64 { return float64(bytes) / float64(n.link) * 100 }
		t.Logf("share: rate=%d seconds=%d link=%d forward=%.1f%% %s=%.1f%% efficiency=%.1f%% fwdbytes=%d %sbytes=%d parallel=%d",
			rate, seconds, n.link, share(n.forward), label, share(loaded),
			share(n.forward+loaded), n.forward, label, loaded, parallel)
	}

	t.Run("transfer_vs_forward", func(t *testing.T) {
		run(t, "transfer", func(n wireCounts) int64 { return n.transfer }, func(ctx context.Context, bridge *Conn, wg *sync.WaitGroup) {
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
		})
	})

	t.Run("mcp_vs_forward", func(t *testing.T) {
		run(t, "mcp", func(n wireCounts) int64 { return n.mcp }, func(ctx context.Context, bridge *Conn, wg *sync.WaitGroup) {
			for range parallel {
				wg.Add(1)
				go func() {
					defer wg.Done()
					msg := bigMessage(1 << 20)
					for bridge.Write(ctx, msg) == nil {
					}
				}()
			}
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
