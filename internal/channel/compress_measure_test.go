package channel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// logText returns n bytes of log-like text with varying fields, which compresses about as well as
// the text that fs_read, log_query and transfer_push carry in practice.
func logText(n int, seed int64) []byte {
	r := rand.New(rand.NewSource(seed))
	hosts := []string{"web01", "web02", "db01", "cache03"}
	msgs := []string{
		"sshd[%d]: Accepted publickey for deploy from 10.%d.%d.%d port %d ssh2",
		"nginx[%d]: GET /api/v1/items/%d?page=%d HTTP/1.1 200 %d %d",
		"systemd[1]: Started Session %d of user deploy (%d,%d,%d,%d)",
		"kernel: [%d.%06d] eth0: link up, speed %d Mbps, duplex full %d",
	}
	var b []byte
	for len(b) < n {
		b = fmt.Appendf(b, "2026-12-17T%02d:%02d:%02d.%03dZ %s ", r.Intn(24), r.Intn(60), r.Intn(60), r.Intn(1000), hosts[r.Intn(len(hosts))])
		b = fmt.Appendf(b, msgs[r.Intn(len(msgs))]+"\n", r.Intn(65536), r.Intn(255), r.Intn(255), r.Intn(255), r.Intn(65536))
	}
	return b[:n]
}

// TestCompressionOnLinks measures the wire bytes and the time of MCP JSON text, a text file sent
// over a transfer stream, and random data, with compression off and at each level, over a slow
// rate-limited link and over a link without a limit (the CPU cost alone). It is a measurement, so
// it runs only with BACKSCRATCHER_TEST_COMPRESSION=1:
//
//	BACKSCRATCHER_TEST_COMPRESSION=1 go test ./internal/channel -run TestCompressionOnLinks -v -count=1
//
// BACKSCRATCHER_TEST_COMPRESSION_RATE (bytes per second, default 1 MiB) sets the slow link.
// BACKSCRATCHER_TEST_COMPRESSION_MIB (default 4) and BACKSCRATCHER_TEST_COMPRESSION_FAST_MIB
// (default 32) set the amount of data of one run on the slow and on the unlimited link.
func TestCompressionOnLinks(t *testing.T) {
	if os.Getenv("BACKSCRATCHER_TEST_COMPRESSION") != "1" {
		t.Skip("set BACKSCRATCHER_TEST_COMPRESSION=1 to measure compression on slow and fast links")
	}
	rate := envInt(t, "BACKSCRATCHER_TEST_COMPRESSION_RATE", 1<<20)
	slowMiB := envInt(t, "BACKSCRATCHER_TEST_COMPRESSION_MIB", 4)
	fastMiB := envInt(t, "BACKSCRATCHER_TEST_COMPRESSION_FAST_MIB", 32)

	random := make([]byte, 1<<20)
	rand.New(rand.NewSource(1)).Read(random)
	text := logText(1<<20, 1)
	// An MCP message of about 32 KiB carries the lines in a JSON string, as fs_read results do.
	var messages []jsonrpc.Message
	var messageSizes []int
	for i := range 8 {
		params, _ := json.Marshal(map[string]string{"text": string(logText(30<<10, int64(i)))})
		m := &jsonrpc.Request{Method: "test/result", Params: params}
		b, _ := jsonrpc.EncodeMessage(m)
		messages, messageSizes = append(messages, m), append(messageSizes, len(b))
	}

	type workload struct {
		name string
		run  func(ctx context.Context, bridge, target *Conn, total int, received *atomic.Int64, done <-chan struct{}) (raw int)
	}
	stream := func(data []byte, chunk int) func(ctx context.Context, bridge, target *Conn, total int, received *atomic.Int64, done <-chan struct{}) int {
		return func(ctx context.Context, bridge, _ *Conn, total int, received *atomic.Int64, done <-chan struct{}) int {
			c, err := bridge.Dial(ctx, KindTransfer, "", 0, 0)
			if err != nil {
				t.Fatal(err)
			}
			sent := 0
			for sent < total {
				n := min(chunk, total-sent)
				off := (sent / chunk) % (len(data) / chunk) * chunk
				if _, err := c.Write(data[off : off+n]); err != nil {
					t.Fatal(err)
				}
				sent += n
			}
			c.(interface{ CloseWrite() error }).CloseWrite()
			<-done
			c.Close()
			return sent
		}
	}
	workloads := []workload{
		{"mcp_json_text", func(ctx context.Context, bridge, target *Conn, total int, received *atomic.Int64, done <-chan struct{}) int {
			raw := 0
			for i := 0; raw < total; i++ {
				raw += messageSizes[i%8]
				if err := bridge.Write(ctx, messages[i%8]); err != nil {
					t.Fatal(err)
				}
			}
			<-done
			return raw
		}},
		{"transfer_text_file", stream(text, 256<<10)},
		{"transfer_random", stream(random, 256<<10)},
	}

	links := []struct {
		name string
		rate int // 0: no limit
		mib  int
	}{
		{fmt.Sprintf("slow_%dKiBps", rate>>10), rate, slowMiB},
		{"fast_unlimited", 0, fastMiB},
	}
	levels := []string{"", CompressFastest, CompressDefault, CompressBetter}
	for _, w := range workloads {
		for _, l := range links {
			for _, level := range levels {
				name := level
				if name == "" {
					name = "off"
				}
				t.Run(w.name+"/"+l.name+"/"+name, func(t *testing.T) {
					var received atomic.Int64
					done := make(chan struct{})
					total := l.mib << 20
					var targetOpt Options
					targetOpt.Features = []string{FileTransfer}
					targetOpt.Handle(KindTransfer, func(ctx context.Context, in *Incoming) {
						c, err := in.Accept()
						if err != nil {
							return
						}
						defer c.Close()
						n, _ := io.Copy(io.Discard, c)
						received.Add(n)
						close(done)
					})
					b2tR, b2tW := io.Pipe()
					t2bR, t2bW := io.Pipe()
					meter := new(Meter)
					var linkW io.Writer = b2tW
					if l.rate > 0 {
						linkW = &rateWriter{w: b2tW, rate: l.rate, done: t.Context().Done()}
					}
					bt := &mcp.IOTransport{Reader: t2bR, Writer: nopWriteCloser{meter.Wrap(linkW)}}
					tt := &mcp.IOTransport{Reader: b2tR, Writer: t2bW}
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
					defer cancel()
					var target mcp.Connection
					var te error
					ready := make(chan struct{})
					go func() { target, te = Target(tt, targetOpt).Connect(ctx); close(ready) }()
					stats := &CompressionStats{}
					bc, be := Client(bt, Options{Features: []string{FileTransfer}, Meter: meter, Compress: level, CompressionStats: stats}).Connect(ctx)
					<-ready
					if be != nil || te != nil {
						t.Fatalf("negotiation: bridge %v, target %v", be, te)
					}
					bridge := bc.(*Conn)
					defer func() { bridge.Close(); target.Close(); b2tW.Close(); t2bW.Close() }()
					mcpDone := done
					if w.name == "mcp_json_text" {
						// The target counts the MCP messages it reads; done closes at the last byte.
						mcpDone = make(chan struct{})
						go func() {
							count := 0
							for sum := 0; sum < total; count++ {
								sum += messageSizes[count%8]
							}
							for got := 0; got < count; got++ {
								if _, err := target.Read(ctx); err != nil {
									return
								}
							}
							close(mcpDone)
						}()
					}
					before := meter.Written()
					start := time.Now()
					raw := w.run(ctx, bridge, bridge, total, &received, mcpDone)
					elapsed := time.Since(start)
					wire := meter.Written() - before
					t.Logf("compression: workload=%s link=%s level=%s raw=%d wire=%d ratio=%.3f ms=%d MiBps=%.1f",
						w.name, l.name, name, raw, wire, float64(wire)/float64(raw), elapsed.Milliseconds(), float64(raw)/(1<<20)/elapsed.Seconds())
				})
			}
		}
	}
}

// TestCompressionThreshold measures what compressing one small frame saves and costs by payload
// size, to choose the threshold below which frames are sent as they are. It runs only with
// BACKSCRATCHER_TEST_COMPRESSION=1.
func TestCompressionThreshold(t *testing.T) {
	if os.Getenv("BACKSCRATCHER_TEST_COMPRESSION") != "1" {
		t.Skip("set BACKSCRATCHER_TEST_COMPRESSION=1 to measure compression of small frames")
	}
	enc, _ := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedDefault), zstd.WithEncoderConcurrency(1))
	dec, _ := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1))
	samples := map[string]func(n int) []byte{
		"json_rpc_result": func(n int) []byte {
			b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 7, "result": map[string]any{"content": []map[string]string{{"type": "text", "text": string(logText(n, 3))}}}})
			return b[:min(n, len(b))]
		},
		"json_rpc_small_reply": func(n int) []byte {
			b := fmt.Appendf(nil, `{"jsonrpc":"2.0","id":%d,"result":{"structuredContent":{"exit_code":0,"stdout":"ok","stderr":"","duration_ms":12,"truncated":false,"job_id":"","timed_out":false,"cwd":"/home/deploy"},"isError":false,"content":[{"type":"text","text":"{\"exit_code\":0}"}]}}`, n)
			for len(b) < n {
				b = append(b, b...)
			}
			return b[:n]
		},
		"random": func(n int) []byte { b := make([]byte, n); rand.New(rand.NewSource(2)).Read(b); return b },
	}
	for _, name := range []string{"json_rpc_result", "json_rpc_small_reply", "random"} {
		for _, n := range []int{64, 128, 192, 256, 384, 512, 1024, 4096, 32768} {
			p := samples[name](n)
			const reps = 2000
			var out []byte
			start := time.Now()
			for range reps {
				out = enc.EncodeAll(p, out[:0])
			}
			encNs := time.Since(start).Nanoseconds() / reps
			start = time.Now()
			var back []byte
			for range reps {
				back, _ = dec.DecodeAll(out, back[:0])
			}
			decNs := time.Since(start).Nanoseconds() / reps
			t.Logf("threshold: sample=%s size=%d compressed=%d saved=%d encode_us=%.1f decode_us=%.1f", name, len(p), len(out), len(p)-len(out), float64(encNs)/1000, float64(decNs)/1000)
		}
	}
}
