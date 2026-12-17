package channel

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// compressible returns n bytes of text that shrink well.
func compressible(n int) []byte {
	return bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog\n"), n/44+1)[:n]
}

func mcpText(n int) jsonrpc.Message {
	params, _ := json.Marshal(string(compressible(n)))
	return &jsonrpc.Request{Method: "test/text", Params: params}
}

func compressPair(t *testing.T, level string, targetNo bool) (*Conn, *Conn) {
	t.Helper()
	bridgeOpt := Options{Features: []string{ForwardLocal}, Compress: level}
	targetOpt := Options{Features: []string{ForwardLocal}, NoCompress: targetNo}
	targetOpt.Handle(KindForward, echo)
	return pair(t, bridgeOpt, targetOpt)
}

func TestCompressionNegotiation(t *testing.T) {
	for _, level := range []string{CompressFastest, CompressDefault, CompressBetter} {
		bridge, target := compressPair(t, level, false)
		for _, c := range []*Conn{bridge, target} {
			if st := c.Compression(); st.Method != "zstd" || st.Level != level || st.Reason != "" {
				t.Errorf("level %s: %+v", level, st)
			}
		}
	}
	for _, tc := range []struct {
		name, level string
		targetNo    bool
		reason      string
	}{
		{"bridge off", "", false, ReasonCompressOff},
		{"target refuses", CompressDefault, true, ReasonCompressRefused},
	} {
		bridge, target := compressPair(t, tc.level, tc.targetNo)
		if st := bridge.Compression(); st.Method != "none" || st.Reason != tc.reason {
			t.Errorf("%s: bridge %+v", tc.name, st)
		}
		if st := target.Compression(); st.Method != "none" {
			t.Errorf("%s: target %+v", tc.name, st)
		}
	}
}

// helloOf starts a target, sends the bridge hello f, and returns the target's hello and Conn.
func helloOf(t *testing.T, f Frame, opt Options) (Frame, *Conn) {
	t.Helper()
	opt.Features = nil
	a, b := NewPipeTransports()
	peer := newRawPeer(t, b)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	conns := make(chan *Conn, 1)
	go func() {
		c, _ := Target(a, opt).Connect(ctx)
		cc, _ := c.(*Conn)
		conns <- cc
	}()
	f.Version = version
	if err := peer.hello(f); err != nil {
		t.Fatal(err)
	}
	got, err := peer.readHello()
	if err != nil {
		t.Fatal(err)
	}
	go io.Copy(io.Discard, peer.r)
	peer.write("ready", Frame{})
	c := <-conns
	if c == nil {
		t.Fatal("target did not connect")
	}
	t.Cleanup(func() { c.Close() })
	return got, c
}

func TestCompressionTargetAnswers(t *testing.T) {
	// An older bridge sends no compression field: the target answers none and does not compress.
	got, c := helloOf(t, Frame{}, Options{})
	if got.Compression != nil || c.Compression().Method != "none" {
		t.Errorf("older bridge: %+v %+v", got.Compression, c.Compression())
	}
	// A level this version does not know falls back to the default.
	got, c = helloOf(t, Frame{Compression: &CompressionHello{Methods: []string{"zstd"}, Level: "ultra"}}, Options{})
	if got.Compression == nil || got.Compression.Method != "zstd" || c.Compression().Level != CompressDefault {
		t.Errorf("unknown level: %+v %+v", got.Compression, c.Compression())
	}
	// No common method.
	got, c = helloOf(t, Frame{Compression: &CompressionHello{Methods: []string{"lz4"}}}, Options{})
	if got.Compression == nil || got.Compression.Refused != "no common method" || c.Compression().Method != "none" {
		t.Errorf("no common method: %+v %+v", got.Compression, c.Compression())
	}
	got, _ = helloOf(t, Frame{Compression: &CompressionHello{Methods: []string{"zstd"}}}, Options{NoCompress: true})
	if got.Compression == nil || got.Compression.Refused != "--no-compress" {
		t.Errorf("no-compress: %+v", got.Compression)
	}
}

// The target hello of an older version has no compression field; the bridge does not compress.
// The compression field is not a feature, so the older receiver of the bridge hello accepts it.
func TestCompressionOlderTarget(t *testing.T) {
	bridge, peer := fakeTarget(t, Options{Features: []string{ForwardLocal}, Compress: CompressDefault}, []string{ForwardLocal})
	if st := bridge.Compression(); st.Method != "none" || st.Reason != ReasonCompressOld {
		t.Fatalf("%+v", st)
	}
	go bridge.Write(context.Background(), mcpText(4000))
	for {
		f, err := peer.read()
		if err != nil {
			t.Fatal(err)
		}
		if f.typ == frameMCP {
			if f.flags != 0 {
				t.Fatalf("flags %#x toward an older target", f.flags)
			}
			return
		}
	}
}

// compressTarget is fakeTarget with an answer to the compression request.
func compressTarget(t *testing.T, bridgeOpt Options, answer *CompressionHello) (*Conn, *rawPeer) {
	t.Helper()
	a, b := NewPipeTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	peer := newRawPeer(t, a)
	go func() {
		if _, err := peer.readHello(); err != nil {
			return
		}
		peer.hello(Frame{Version: version, Features: []string{ForwardLocal}, Compression: answer})
		for {
			f, err := peer.read()
			if err != nil {
				return
			}
			if f.typ == frameReady {
				peer.write("ready", Frame{})
				return
			}
		}
	}()
	bridgeOpt.Features = []string{ForwardLocal}
	c, err := Client(b, bridgeOpt).Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c.(*Conn), peer
}

func TestCompressionRefusalReasons(t *testing.T) {
	for _, tc := range []struct {
		answer *CompressionHello
		want   string
	}{
		{&CompressionHello{Refused: "--no-compress"}, ReasonCompressRefused},
		{&CompressionHello{Refused: "no common method"}, ReasonCompressNoCommon},
		{&CompressionHello{Method: "lz4"}, ReasonCompressNoCommon},
	} {
		bridge, _ := compressTarget(t, Options{Compress: CompressDefault}, tc.answer)
		if st := bridge.Compression(); st.Method != "none" || st.Reason != tc.want {
			t.Errorf("%+v: %+v", tc.answer, st)
		}
	}
}

func decode(t *testing.T, f frame) []byte {
	t.Helper()
	dec, _ := zstd.NewReader(nil)
	out, err := dec.DecodeAll(f.payload, nil)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Frames below the threshold and frames that do not shrink go uncompressed; the others carry the
// flag. In flight counts the wire bytes.
func TestCompressionSenderDecisions(t *testing.T) {
	bridge, peer := compressTarget(t, Options{Compress: CompressDefault}, &CompressionHello{Method: "zstd"})
	small := &jsonrpc.Request{Method: "t/s", Params: []byte(`"abc"`)}
	text := mcpText(5000)
	noise := make([]byte, 2000)
	rand.Read(noise)
	go func() {
		for _, m := range []jsonrpc.Message{small, text} {
			bridge.Write(context.Background(), m)
		}
	}()
	f, _ := peer.read()
	if f.typ != frameMCP || f.flags != 0 {
		t.Fatalf("small: type %#x flags %#x", f.typ, f.flags)
	}
	f, _ = peer.read()
	want, _ := jsonrpc.EncodeMessage(text)
	if f.typ != frameMCP || f.flags != flagCompressed || len(f.payload) >= len(want)/5 || !bytes.Equal(decode(t, f), want) {
		t.Fatalf("text: type %#x flags %#x len %d", f.typ, f.flags, len(f.payload))
	}
	// In flight is the wire size of what was written.
	bridge.flightMu.Lock()
	flight := bridge.flightBytes
	bridge.flightMu.Unlock()
	if raw := len(want); flight >= raw/2 {
		t.Errorf("in flight %d for a payload of %d bytes", flight, raw)
	}
	// Data that does not shrink is sent as it is; text in a DATA frame is compressed.
	conn, id := dialVia(t, bridge, peer)
	defer conn.Close()
	for _, tc := range []struct {
		name string
		data []byte
		flag byte
	}{{"noise", noise, 0}, {"text", compressible(20000), flagCompressed}, {"small text", compressible(100), 0}} {
		go conn.Write(tc.data)
		f, err := peer.read()
		for err == nil && f.typ != frameData {
			f, err = peer.read()
		}
		if err != nil || f.id != id || f.flags != tc.flag {
			t.Errorf("%s: %v type %#x flags %#x", tc.name, err, f.typ, f.flags)
		}
	}
}

// dialVia opens a forward stream on bridge and answers the open as the target peer.
func dialVia(t *testing.T, bridge *Conn, peer *rawPeer) (net.Conn, uint64) {
	t.Helper()
	type result struct {
		c   net.Conn
		err error
	}
	res := make(chan result, 1)
	go func() {
		c, err := bridge.Dial(context.Background(), KindForward, "localhost", 80, 1)
		res <- result{c, err}
	}()
	for {
		f, err := peer.read()
		if err != nil {
			t.Fatal(err)
		}
		if f.typ == frameOpen {
			peer.write("open_result", Frame{ID: f.id})
			r := <-res
			if r.err != nil {
				t.Fatal(r.err)
			}
			return r.c, f.id
		}
	}
}

// A large message is cut into parts first and each part is compressed; flagMore stays.
func TestCompressionParts(t *testing.T) {
	bridge, peer := compressTarget(t, Options{Compress: CompressFastest}, &CompressionHello{Method: "zstd"})
	m := mcpText(300 << 10)
	want, _ := jsonrpc.EncodeMessage(m)
	go bridge.Write(context.Background(), m)
	var got []byte
	for {
		f, err := peer.read()
		if err != nil {
			t.Fatal(err)
		}
		if f.typ != frameMCPPart || f.flags&flagCompressed == 0 {
			t.Fatalf("type %#x flags %#x", f.typ, f.flags)
		}
		got = append(got, decode(t, f)...)
		if f.flags&flagMore == 0 {
			break
		}
		if f.flags != flagMore|flagCompressed {
			t.Fatalf("flags %#x", f.flags)
		}
	}
	if !bytes.Equal(got, want) {
		t.Fatal("parts differ")
	}
}

func TestCompressionRoundTrip(t *testing.T) {
	for _, level := range []string{CompressFastest, CompressDefault, CompressBetter} {
		bridge, target := compressPair(t, level, false)
		// MCP: whole and in parts, both directions.
		for _, n := range []int{1000, 100 << 10, 3 << 20} {
			m := mcpText(n)
			want, _ := jsonrpc.EncodeMessage(m)
			for _, w := range []*Conn{bridge, target} {
				r := target
				if w == target {
					r = bridge
				}
				go w.Write(context.Background(), m)
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				got, err := r.Read(ctx)
				cancel()
				if err != nil {
					t.Fatal(err)
				}
				if b, _ := jsonrpc.EncodeMessage(got); !bytes.Equal(b, want) {
					t.Fatalf("%s: message of %d bytes differs", level, n)
				}
			}
		}
		// DATA: text and noise through an echoing stream.
		noise := make([]byte, 100<<10)
		rand.Read(noise)
		for _, payload := range [][]byte{compressible(1 << 20), noise, {1}} {
			c, err := bridge.Dial(context.Background(), KindForward, "localhost", 80, 1)
			if err != nil {
				t.Fatal(err)
			}
			if err := roundTrip(c, payload); err != nil {
				t.Fatalf("%s: %v", level, err)
			}
		}
		st := bridge.Compression()
		if st.SentWireBytes >= st.SentBytes/2 || st.ReceivedWireBytes >= st.ReceivedBytes/2 || st.SentBytes < 1<<20 {
			t.Errorf("%s: %+v", level, st)
		}
	}
}

// Without compression the stats count the payloads, and wire bytes equal raw bytes.
func TestCompressionStatsWithoutCompression(t *testing.T) {
	bridge, target := compressPair(t, "", false)
	m := mcpText(5000)
	go bridge.Write(context.Background(), m)
	if _, err := target.Read(context.Background()); err != nil {
		t.Fatal(err)
	}
	b, _ := jsonrpc.EncodeMessage(m)
	st, rt := bridge.Compression(), target.Compression()
	if st.SentBytes != int64(len(b)) || st.SentWireBytes != st.SentBytes || rt.ReceivedBytes != st.SentBytes || rt.ReceivedWireBytes != st.SentBytes {
		t.Errorf("%+v %+v", st, rt)
	}
}

// Shared stats continue over connections.
func TestCompressionStatsShared(t *testing.T) {
	stats := &CompressionStats{}
	for range 2 {
		bridgeOpt := Options{Features: []string{ForwardLocal}, Compress: CompressDefault, CompressionStats: stats}
		bridge, target := pair(t, bridgeOpt, Options{Features: []string{ForwardLocal}})
		go bridge.Write(context.Background(), mcpText(2000))
		if _, err := target.Read(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if s := stats.Snapshot(); s.SentBytes < 4000 || s.SentWireBytes >= s.SentBytes {
		t.Errorf("%+v", s)
	}
}

// compressedFrame returns a frame with a zstd payload of data.
func compressedFrame(typ byte, id uint64, flags byte, data []byte) frame {
	enc, _ := zstd.NewWriter(nil)
	return frame{typ: typ, id: id, flags: flags | flagCompressed, payload: enc.EncodeAll(data, nil)}
}

func waitClosed(t *testing.T, c *Conn, what string) {
	t.Helper()
	select {
	case <-c.Done():
	case <-time.After(5 * time.Second):
		t.Fatalf("%s: the connection stayed open", what)
	}
}

func TestCompressionReceiveChecks(t *testing.T) {
	zeros := func(n int) []byte { return make([]byte, n) }
	msg, _ := jsonrpc.EncodeMessage(mcpText(1000))
	for _, tc := range []struct {
		name   string
		answer *CompressionHello
		bad    frame
	}{
		{"not negotiated", nil, compressedFrame(frameMCP, 0, 0, msg)},
		{"data over the limit", &CompressionHello{Method: "zstd"}, compressedFrame(frameMCPPart, 0, flagMore, zeros(frameSize+1))},
		{"corrupt", &CompressionHello{Method: "zstd"}, frame{typ: frameMCP, flags: flagCompressed, payload: []byte("not zstd at all, really")}},
		{"truncated", &CompressionHello{Method: "zstd"}, func() frame {
			f := compressedFrame(frameMCP, 0, 0, msg)
			f.payload = f.payload[:len(f.payload)-3]
			return f
		}()},
		{"not an MCP message", &CompressionHello{Method: "zstd"}, compressedFrame(frameMCP, 0, 0, []byte("{{{{{{{{{{"))},
	} {
		bridge, peer := compressTarget(t, Options{Compress: CompressDefault}, tc.answer)
		if err := peer.writeFrame(tc.bad); err != nil {
			t.Fatal(err)
		}
		waitClosed(t, bridge, tc.name)
	}
	// The limit of an MCP frame is larger than that of a part.
	bridge, peer := compressTarget(t, Options{Compress: CompressDefault}, &CompressionHello{Method: "zstd"})
	big, _ := jsonrpc.EncodeMessage(mcpText(100 << 10))
	if err := peer.writeFrame(compressedFrame(frameMCP, 0, 0, big)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := bridge.Read(ctx); err != nil {
		t.Fatal(err)
	}
	// A compressed frame of a type that cannot carry the flag is a violation (header check).
	for _, typ := range []byte{frameOpen, frameWindow, frameClose, frameAck, framePing} {
		if checkHeader(typ, flagCompressed, 0, map[bool]uint64{true: 1, false: 0}[rules[typ].stream], 8) == nil {
			t.Errorf("flag accepted on frame type %#x", typ)
		}
	}
	for _, ok := range []struct {
		typ, flags byte
	}{{frameMCP, flagCompressed}, {frameData, flagCompressed}, {frameMCPPart, flagCompressed}, {frameMCPPart, flagCompressed | flagMore}} {
		id := uint64(0)
		if rules[ok.typ].stream {
			id = 1
		}
		if err := checkHeader(ok.typ, ok.flags, 0, id, 5); err != nil {
			t.Errorf("%#x %#x: %v", ok.typ, ok.flags, err)
		}
	}
	if checkHeader(frameMCP, flagMore, 0, 0, 5) == nil {
		t.Error("flagMore accepted on MCP")
	}
}

// The stream window counts decompressed bytes: 16 frames of 32 KiB fill the 512 KiB window though
// they are a few bytes each on the wire, and one more is a violation.
func TestCompressionWindowCountsDecompressedBytes(t *testing.T) {
	bridge, peer := compressTarget(t, Options{Compress: CompressDefault}, &CompressionHello{Method: "zstd"})
	conn, id := dialVia(t, bridge, peer)
	defer conn.Close()
	data := compressedFrame(frameData, id, 0, make([]byte, frameSize))
	if len(data.payload) > 100 {
		t.Fatalf("zeros took %d bytes", len(data.payload))
	}
	for range windowSize / frameSize {
		if err := peer.writeFrame(data); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case <-bridge.Done():
		t.Fatal("the window was filled but not exceeded")
	case <-time.After(200 * time.Millisecond):
	}
	peer.writeFrame(data)
	waitClosed(t, bridge, "window exceeded")
}

// The Meter, and so the fair share between MCP and data, counts wire bytes.
func TestCompressionMeterCountsWireBytes(t *testing.T) {
	meter := new(Meter)
	b2tR, b2tW := io.Pipe()
	t2bR, t2bW := io.Pipe()
	a := &mcp.IOTransport{Reader: b2tR, Writer: t2bW}
	b := &mcp.IOTransport{Reader: t2bR, Writer: nopWriteCloser{meter.Wrap(b2tW)}}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	type res struct {
		c   *Conn
		err error
	}
	targetC := make(chan res, 1)
	go func() {
		c, err := Target(a, Options{Features: []string{ForwardLocal}}).Connect(ctx)
		cc, _ := c.(*Conn)
		targetC <- res{cc, err}
	}()
	bridge, err := Client(b, Options{Features: []string{ForwardLocal}, Compress: CompressDefault, Meter: meter}).Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	r := <-targetC
	if r.err != nil {
		t.Fatal(r.err)
	}
	defer bridge.Close()
	defer r.c.Close()
	before := meter.Written()
	m := mcpText(200 << 10)
	raw, _ := jsonrpc.EncodeMessage(m)
	go bridge.Write(ctx, m)
	if _, err := r.c.Read(ctx); err != nil {
		t.Fatal(err)
	}
	if n := meter.Written() - before; n <= 0 || n >= int64(len(raw))/10 {
		t.Errorf("meter counted %d bytes for a message of %d bytes", n, len(raw))
	}
}
