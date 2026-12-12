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
// transfer_push does not open streams. The bridge sends every chunk (1 MiB of file, about 1.33 MiB
// after base64) as one fs_write MCP message, with 4 files in parallel by default. So the transfer
// load is 4 writers of MCP messages of that size, and the forward is one KindForward stream that
// writes all the time, both in the same direction over the metered rate-limited link.
func TestShareOnSlowLink(t *testing.T) {
	if os.Getenv("BACKSCRATCHER_TEST_BANDWIDTH") != "1" {
		t.Skip("set BACKSCRATCHER_TEST_BANDWIDTH=1 to measure the share of a forward on a slow link")
	}
	rate := envInt(t, "BACKSCRATCHER_TEST_BANDWIDTH_RATE", 1<<20)
	seconds := envInt(t, "BACKSCRATCHER_TEST_BANDWIDTH_SECONDS", 20)
	const (
		parallel = 4
		msgSize  = (1 << 20) / 3 * 4 // base64 of one transfer chunk
	)
	bridge, _, meter, received := meteredPair(t, rate, 0)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var mcp atomic.Int64 // bytes of the MCP messages written
	var wg sync.WaitGroup
	for range parallel {
		wg.Add(1)
		go func() {
			defer wg.Done()
			msg := bigMessage(msgSize)
			for bridge.Write(ctx, msg) == nil {
				mcp.Add(msgSize)
			}
		}()
	}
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
	link0, mcp0, data0 := meter.Written(), mcp.Load(), received.Load()
	time.Sleep(time.Duration(seconds) * time.Second)
	link, mcpBytes, data := meter.Written()-link0, mcp.Load()-mcp0, received.Load()-data0
	cancel()
	c.Close()
	wg.Wait()
	// A message counts when its write returns, so up to parallel messages are in flight at each
	// end of the window; the transfer share is accurate to about that much. The forward share is
	// the rest of the link (stream frames, window updates), so it includes their framing.
	transfer := float64(mcpBytes) / float64(link) * 100
	t.Logf("share: rate=%d seconds=%d link=%d forward=%.1f%% transfer=%.1f%% fwdbytes=%d (%.1f%% of link) xferbytes=%d parallel=%d",
		rate, seconds, link, 100-transfer, transfer, data, float64(data)/float64(link)*100, mcpBytes, parallel)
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
