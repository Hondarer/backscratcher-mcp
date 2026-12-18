package session

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/bridge"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func TestStartRejectsInvalidCompress(t *testing.T) {
	shortDir(t)
	var out, errBuf bytes.Buffer
	code := Main([]string{"start", "--compress", "invalid", "--", "true"}, cmdline.IO{Stdout: &out, Stderr: &errBuf})
	if code != cmdline.ExitUsage || !strings.Contains(errBuf.String(), "--compress") {
		t.Fatalf("code = %d, stdout = %q, stderr = %q, want exit %d mentioning --compress", code, out.String(), errBuf.String(), cmdline.ExitUsage)
	}
}

// session status carries the compression object once the session is ready.
func TestStatusCompression(t *testing.T) {
	for _, tc := range []struct {
		name     string
		compress string
		refuse   bool
		method   string
		reason   string
	}{
		{"used", "better", false, "zstd", ""},
		{"off", "off", false, "none", "--compress off"},
		{"refused", "default", true, "none", "the target refuses compression (--no-compress)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := shortDir(t)
			remote := backscratcherWith(t, policy.Options{}, func(o *channel.Options) { o.NoCompress = tc.refuse })
			startServe(t, serveOptions{Name: "z", Remote: remote, Bridge: bridge.Options{Compress: tc.compress}})
			st, err := Status("z")
			if err != nil {
				t.Fatal(err)
			}
			c := st.Compression
			if c == nil || c.Method != tc.method || c.Reason != tc.reason || c.SentBytes == 0 || c.ReceivedBytes == 0 {
				t.Fatalf("compression = %+v", c)
			}
			if tc.method == "zstd" && c.Level != tc.compress {
				t.Errorf("level %q", c.Level)
			}
			if tc.method == "none" && (c.SentWireBytes != c.SentBytes || c.ReceivedWireBytes != c.ReceivedBytes) {
				t.Errorf("wire bytes differ without compression: %+v", c)
			}
			// The JSON of the status uses the documented names; the state file has no totals.
			b, _ := json.Marshal(st)
			var m map[string]map[string]any
			json.Unmarshal(b, &m)
			for _, k := range []string{"method", "sent_bytes", "sent_wire_bytes", "received_bytes", "received_wire_bytes"} {
				if _, ok := m["compression"][k]; !ok {
					t.Errorf("%s missing from %s", k, b)
				}
			}
			file, err := os.ReadFile(filepath.Join(dir, "z.json"))
			if err != nil || strings.Contains(string(file), "compression") {
				t.Errorf("state file: %v %s", err, file)
			}
		})
	}
}

// The totals continue after the session reconnects.
func TestStatusCompressionAfterReconnect(t *testing.T) {
	shortDir(t)
	first := &cuttable{Transport: backscratcher(t, policy.Options{})}
	hold := make(chan struct{})
	second := &cuttable{Transport: backscratcher(t, policy.Options{}), hold: hold}
	redial := func() mcp.Transport { return second }
	startServe(t, serveOptions{Name: "zr", Remote: first, Bridge: bridge.Options{Compress: "default", Reconnect: true, ReconnectTimeout: time.Minute, Redial: redial}})
	before, _ := Status("zr")
	first.cut()
	close(hold)
	deadline := time.Now().Add(15 * time.Second)
	for {
		st, err := Status("zr")
		if err == nil && st.State == "ready" && st.Compression != nil && st.Compression.ReceivedBytes > before.Compression.ReceivedBytes {
			if st.Compression.SentBytes < before.Compression.SentBytes || st.Compression.Method != "zstd" {
				t.Fatalf("after %+v, before %+v", st.Compression, before.Compression)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("totals did not continue: %+v", st)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
