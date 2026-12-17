package channel

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// sample returns a valid frame of each type.
func sample(typ byte) frame {
	switch typ {
	case frameHello:
		return newFrame("hello", Frame{Version: version, Features: []string{ForwardLocal}})
	case frameReady:
		return frame{typ: typ}
	case frameMCP:
		return frame{typ: typ, payload: []byte(`{"jsonrpc":"2.0","method":"x"}`)}
	case frameMCPPart:
		return frame{typ: typ, flags: flagMore, payload: []byte(`{"jsonrpc":`)}
	case frameOpen:
		return newFrame("open", Frame{ID: 7, Kind: KindForward, Host: "h", Port: 80, Forward: 2, DenyCIDRs: []string{"10.0.0.0/8"}})
	case frameOpenResult:
		return newFrame("open_result", Frame{ID: 7, Error: CodeLimit})
	case frameData:
		return frame{typ: typ, id: 7, payload: []byte{0, 1, 2, 0xff}}
	case frameWindow:
		return frame{typ: typ, id: 7, payload: u32(windowSize)}
	case frameHalfClose:
		return frame{typ: typ, id: 7}
	case frameClose:
		return newFrame("close", Frame{ID: 7, Error: CodeAborted})
	case frameListen:
		return newFrame("listen", Frame{Forward: 1, Bind: "127.0.0.1", Port: 8080})
	case frameListenResult:
		return newFrame("listen_result", Frame{Forward: 1, Port: 8080})
	case frameUnlisten:
		return newFrame("unlisten", Frame{Forward: 1})
	case frameAck:
		return frame{typ: typ, payload: u64(1 << 40)}
	case frameReport:
		return newFrame("limit", Frame{ID: 9, Kind: KindForward, Host: "h", Port: 1, Forward: 3})
	case framePing, framePong:
		return frame{typ: typ, payload: u64(0xdeadbeef)}
	}
	panic("no sample")
}

// All 17 frame types survive a round trip, with the header laid out as specified.
func TestFrameRoundTrip(t *testing.T) {
	for typ := frameHello; typ <= frameLast; typ++ {
		f := sample(typ)
		var buf bytes.Buffer
		if err := writeWire(bufio.NewWriter(&buf), f); err != nil {
			t.Fatalf("type %#x: %v", typ, err)
		}
		raw := buf.Bytes()
		if len(raw) != frameHeaderSize+len(f.payload) || raw[0] != typ || raw[1] != f.flags || raw[2] != 0 || raw[3] != 0 ||
			binary.BigEndian.Uint64(raw[4:]) != f.id || binary.BigEndian.Uint32(raw[12:]) != uint32(len(f.payload)) {
			t.Fatalf("type %#x: header %x", typ, raw[:frameHeaderSize])
		}
		var scratch []byte
		got, err := readWire(&buf, &scratch)
		if err != nil || got.typ != f.typ || got.flags != f.flags || got.id != f.id || !bytes.Equal(got.payload, f.payload) {
			t.Fatalf("type %#x: got %+v, %v; want %+v", typ, got, err, f)
		}
	}
	if frameLast != 0x11 {
		t.Fatalf("last frame type %#x", frameLast)
	}
}

// JSON control frames carry their fields in the payload and the stream ID in the header.
func TestControlFramesCarryFields(t *testing.T) {
	want := Frame{ID: 7, Kind: KindForward, Host: "h", Port: 80, Forward: 2, DenyCIDRs: []string{"10.0.0.0/8"}}
	f := newFrame("open", want)
	if f.typ != frameOpen || f.id != 7 || strings.Contains(string(f.payload), `"id"`) {
		t.Fatalf("open frame %+v %s", f, f.payload)
	}
	got, err := decodeJSON(f)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("decoded %+v, %v", got, err)
	}
	if f := newFrame("close", Frame{ID: 4}); len(f.payload) != 0 || f.id != 4 {
		t.Fatalf("normal close %+v", f)
	}
	if f := newFrame("open_result", Frame{ID: 4}); len(f.payload) != 0 {
		t.Fatalf("open result %+v", f)
	}
	note := newFrame("open_result", Frame{ID: 4, Reason: "unresolved: denied ranges not checked"})
	decoded, err := decodeJSON(note)
	if err != nil || note.id != 4 || len(note.payload) == 0 || !strings.Contains(string(note.payload), `"reason"`) || decoded.Reason != "unresolved: denied ranges not checked" || decoded.ID != 4 || decoded.Error != "" {
		t.Fatalf("open result note %+v %s decoded %+v %v", note, note.payload, decoded, err)
	}
	r := newFrame("auth_failed", Frame{ID: 5})
	if rep, _ := decodeJSON(r); r.id != 0 || r.typ != frameReport || rep.Report != "auth_failed" || rep.ID != 5 {
		t.Fatalf("report %+v %s", r, r.payload)
	}
}

func header(typ, flags byte, reserved uint16, id uint64, n uint32) []byte {
	h := make([]byte, frameHeaderSize)
	h[0], h[1] = typ, flags
	binary.BigEndian.PutUint16(h[2:], reserved)
	binary.BigEndian.PutUint64(h[4:], id)
	binary.BigEndian.PutUint32(h[12:], n)
	return h
}

func TestHeaderValidation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		h        []byte
		accepted bool
	}{
		{"data 1 byte", header(frameData, 0, 0, 1, 1), true},
		{"data frameSize", header(frameData, 0, 0, 1, frameSize), true},
		{"data empty", header(frameData, 0, 0, 1, 0), false},
		{"data too long", header(frameData, 0, 0, 1, frameSize+1), false},
		{"data without stream", header(frameData, 0, 0, 0, 1), false},
		{"unknown type 0", header(0, 0, 0, 0, 0), false},
		{"unknown type", header(frameLast+1, 0, 0, 0, 0), false},
		{"unknown type 0xff", header(0xff, 0, 0, 1, 0), false},
		{"reserved", header(frameReady, 0, 1, 0, 0), false},
		{"flags on data", header(frameData, flagMore, 0, 1, 1), false},
		{"flags on mcp", header(frameMCP, flagMore, 0, 0, 1), false},
		{"bad flag on part", header(frameMCPPart, 0x04, 0, 0, 1), false},
		{"part last", header(frameMCPPart, 0, 0, 0, frameSize), true},
		{"part more", header(frameMCPPart, flagMore, 0, 0, 1), true},
		{"part too long", header(frameMCPPart, 0, 0, 0, frameSize+1), false},
		{"part empty", header(frameMCPPart, 0, 0, 0, 0), false},
		{"part with stream", header(frameMCPPart, 0, 0, 1, 1), false},
		{"mcp max", header(frameMCP, 0, 0, 0, maxMessage), true},
		{"mcp over max", header(frameMCP, 0, 0, 0, maxMessage+1), false},
		{"mcp with stream", header(frameMCP, 0, 0, 3, 1), false},
		{"hello max", header(frameHello, 0, 0, 0, maxControlPayload), true},
		{"hello over max", header(frameHello, 0, 0, 0, maxControlPayload+1), false},
		{"hello with stream", header(frameHello, 0, 0, 1, 2), false},
		{"ready with payload", header(frameReady, 0, 0, 0, 1), false},
		{"ready with stream", header(frameReady, 0, 0, 1, 0), false},
		{"open", header(frameOpen, 0, 0, 1, 2), true},
		{"open without stream", header(frameOpen, 0, 0, 0, 2), false},
		{"open over max", header(frameOpen, 0, 0, 1, maxControlPayload+1), false},
		{"open result ok", header(frameOpenResult, 0, 0, 2, 0), true},
		{"open result error", header(frameOpenResult, 0, 0, 2, 20), true},
		{"open result without stream", header(frameOpenResult, 0, 0, 0, 0), false},
		{"window", header(frameWindow, 0, 0, 1, 4), true},
		{"window short", header(frameWindow, 0, 0, 1, 3), false},
		{"window long", header(frameWindow, 0, 0, 1, 5), false},
		{"window without stream", header(frameWindow, 0, 0, 0, 4), false},
		{"half close", header(frameHalfClose, 0, 0, 1, 0), true},
		{"half close with payload", header(frameHalfClose, 0, 0, 1, 1), false},
		{"half close without stream", header(frameHalfClose, 0, 0, 0, 0), false},
		{"close normal", header(frameClose, 0, 0, 1, 0), true},
		{"close aborted", header(frameClose, 0, 0, 1, 17), true},
		{"close without stream", header(frameClose, 0, 0, 0, 0), false},
		{"listen", header(frameListen, 0, 0, 0, 5), true},
		{"listen with stream", header(frameListen, 0, 0, 1, 5), false},
		{"listen result", header(frameListenResult, 0, 0, 0, 5), true},
		{"unlisten", header(frameUnlisten, 0, 0, 0, 5), true},
		{"report", header(frameReport, 0, 0, 0, 5), true},
		{"report with stream", header(frameReport, 0, 0, 5, 5), false},
		{"ack", header(frameAck, 0, 0, 0, 8), true},
		{"ack short", header(frameAck, 0, 0, 0, 4), false},
		{"ack with stream", header(frameAck, 0, 0, 1, 8), false},
		{"ping", header(framePing, 0, 0, 0, 8), true},
		{"ping long", header(framePing, 0, 0, 0, 9), false},
		{"ping with stream", header(framePing, 0, 0, 1, 8), false},
		{"pong", header(framePong, 0, 0, 0, 8), true},
		{"pong short", header(framePong, 0, 0, 0, 7), false},
	} {
		h := tc.h
		err := checkHeader(h[0], h[1], binary.BigEndian.Uint16(h[2:]), binary.BigEndian.Uint64(h[4:]), binary.BigEndian.Uint32(h[12:]))
		if (err == nil) != tc.accepted {
			t.Errorf("%s: %v, accepted %v", tc.name, err, tc.accepted)
		}
	}
}

// A frame cut short is an error, not a short frame; a rejected header is a protocol error.
func TestReadWireErrors(t *testing.T) {
	var scratch []byte
	if _, err := readWire(bytes.NewReader(append(header(frameData, 0, 0, 1, 10), 1, 2, 3)), &scratch); err == nil || err == io.EOF {
		t.Errorf("short payload: %v", err)
	}
	if _, err := readWire(bytes.NewReader(header(frameData, 0, 0, 1, 10)[:7]), &scratch); err == nil {
		t.Error("short header accepted")
	}
	_, err := readWire(bytes.NewReader(header(0x55, 0, 0, 0, 0)), &scratch)
	if _, ok := err.(*errProtocol); !ok {
		t.Errorf("unknown type: %T %v", err, err)
	}
}

func TestPreamble(t *testing.T) {
	if err := checkPreamble(magicV3); err != nil {
		t.Fatal(err)
	}
	if magicV3 != [8]byte{0x00, 'B', 'S', 'C', 'H', 0x03, 0x00, 0x00} {
		t.Fatalf("magic %x", magicV3)
	}
	v4 := magicV3
	v4[5] = 4
	if err := checkPreamble(v4); err == nil || !strings.Contains(err.Error(), "unsupported channel wire version 4; update backscratcher on both ends") {
		t.Errorf("version 4: %v", err)
	}
	for name, mod := range map[string]func(*[8]byte){
		"bad letter": func(b *[8]byte) { b[2] = 'X' },
		"reserved":   func(b *[8]byte) { b[6] = 1 },
		"reserved 2": func(b *[8]byte) { b[7] = 1 },
	} {
		b := magicV3
		mod(&b)
		if err := checkPreamble(b); err == nil || !strings.Contains(err.Error(), "invalid channel preamble; update backscratcher on both ends") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// connectTargetFrom runs a target over a stream whose other end the test drives by hand.
func connectTargetFrom(t *testing.T, opt Options) (*rawPeer, <-chan error, <-chan mcp.Connection) {
	t.Helper()
	a, b := NewPipeTransports()
	peer := newRawPeer(t, b)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	t.Cleanup(cancel)
	errs, conns := make(chan error, 1), make(chan mcp.Connection, 1)
	go func() {
		c, err := Target(a, opt).Connect(ctx)
		conns <- c
		errs <- err
	}()
	return peer, errs, conns
}

func TestTargetRejectsBadPreamble(t *testing.T) {
	v4 := magicV3
	v4[5] = 4
	bad := magicV3
	bad[1] = 'X'
	for _, tc := range []struct {
		name string
		pre  []byte
		want string
	}{
		{"wire version 4", v4[:], "unsupported channel wire version 4; update backscratcher on both ends"},
		{"invalid magic", bad[:], "invalid channel preamble; update backscratcher on both ends"},
	} {
		peer, errs, _ := connectTargetFrom(t, Options{})
		peer.writeBytes(tc.pre)
		if err := <-errs; err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

// A hello that breaks the framing rules ends the negotiation.
func TestTargetRejectsBadHello(t *testing.T) {
	for name, bytes := range map[string][]byte{
		"reserved set":    header(frameHello, 0, 1, 0, 2),
		"hello on stream": header(frameHello, 0, 0, 1, 2),
		"flags set":       header(frameHello, 1, 0, 0, 2),
		"not hello":       header(frameReady, 0, 0, 0, 0),
		"too long":        header(frameHello, 0, 0, 0, maxControlPayload+1),
	} {
		peer, errs, _ := connectTargetFrom(t, Options{})
		peer.writeBytes(append(append([]byte(nil), magicV3[:]...), bytes...))
		if err := <-errs; err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// A v2 or v1 peer is told to update both ends.
func TestTargetRejectsOlderChannels(t *testing.T) {
	for _, method := range []string{"backscratcher/channel/hello", "backscratcher/proxy/hello"} {
		for _, opt := range []Options{{}, {Features: []string{ForwardLocal}}, {Features: []string{HTTPProxy}}, {Features: []string{RemoteDNS}}} {
			peer, errs, _ := connectTargetFrom(t, opt)
			peer.writeBytes([]byte(`{"jsonrpc":"2.0","method":"` + method + `","params":{"version":2}}` + "\n"))
			err := <-errs
			if err == nil || !strings.Contains(err.Error(), "peer uses an older channel protocol (v2 or earlier); update backscratcher on both ends") {
				t.Errorf("%s with %v: %v", method, opt.Features, err)
			}
		}
	}
}

// Plain MCP, whether it starts with the brace or with whitespace, passes through the target, which
// answers a client that never heard of the channel. The proxy and DNS features still need the channel.
func TestTargetPlainMCP(t *testing.T) {
	for _, lead := range []string{"", " ", "\n\t "} {
		peer, errs, conns := connectTargetFrom(t, Options{Features: []string{ForwardLocal}})
		peer.writeBytes([]byte(lead + `{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n"))
		if err := <-errs; err != nil {
			t.Fatalf("lead %q: %v", lead, err)
		}
		c := <-conns
		msg, err := c.Read(context.Background())
		if req, ok := msg.(*jsonrpc.Request); err != nil || !ok || req.Method != "initialize" {
			t.Fatalf("lead %q: first message %v, %v", lead, msg, err)
		}
		go c.Write(context.Background(), &jsonrpc.Response{ID: req(msg).ID, Result: []byte(`{}`)}) // a pipe write waits for the reader
		line, err := peer.r.ReadString('\n')
		if err != nil || !strings.Contains(line, `"id":1`) || !strings.Contains(line, `"result"`) {
			t.Fatalf("lead %q: answer %q, %v", lead, line, err)
		}
		c.Close()
	}
	for _, f := range []string{HTTPProxy, RemoteDNS} {
		peer, errs, _ := connectTargetFrom(t, Options{Features: []string{f}})
		peer.writeBytes([]byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n"))
		want := "--proxy"
		if f == RemoteDNS {
			want = "--remote-dns"
		}
		if err := <-errs; err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", f, err)
		}
	}
}

func req(m jsonrpc.Message) *jsonrpc.Request { return m.(*jsonrpc.Request) }

// With the end of input before any byte, the target is plain MCP unless a feature needs the channel.
func TestTargetEOFBeforeFirstByte(t *testing.T) {
	peer, errs, conns := connectTargetFrom(t, Options{Features: []string{ForwardLocal}})
	peer.s.Close()
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
	if _, err := (<-conns).Read(context.Background()); err == nil {
		t.Fatal("read after the end of input succeeded")
	}
	peer, errs, _ = connectTargetFrom(t, Options{Features: []string{RemoteDNS}})
	peer.s.Close()
	if err := <-errs; err == nil || !strings.Contains(err.Error(), "--remote-dns") {
		t.Fatalf("DNS target: %v", err)
	}
	peer, errs, _ = connectTargetFrom(t, Options{Features: []string{HTTPProxy}})
	peer.s.Close()
	if err := <-errs; err == nil || !strings.Contains(err.Error(), "--proxy") {
		t.Fatalf("proxy target: %v", err)
	}
}

// A bridge that gets anything but the preamble back names the likely cause.
func TestBridgeRejectsNonV3Peers(t *testing.T) {
	v4 := magicV3
	v4[5] = 4
	for _, tc := range []struct {
		name string
		resp []byte
		want string
	}{
		{"JSON-RPC error", []byte(`{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"parse error"}}` + "\n"), "does not support channel protocol v3"},
		{"plain text", []byte("hello\n"), "does not support channel protocol v3 (possibly an older backscratcher); update backscratcher on both ends"},
		{"wire version 4", v4[:], "unsupported channel wire version 4"},
		{"bad preamble", append([]byte{0}, make([]byte, 7)...), "invalid channel preamble"},
	} {
		a, b := NewPipeTransports()
		peer := newRawPeer(t, a)
		go func() {
			peer.readHello()
			peer.writeBytes(tc.resp)
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, err := Client(b, Options{Features: []string{ForwardLocal}}).Connect(ctx)
		cancel()
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

// The bridge reports the missing option from the target's own hello.
func TestBridgeReportsMissingFeature(t *testing.T) {
	a, b := NewPipeTransports()
	peer := newRawPeer(t, a)
	go func() {
		peer.readHello()
		peer.hello(Frame{Version: version})
	}()
	_, err := Client(b, Options{Features: []string{ForwardLocal}}).Connect(context.Background())
	if err == nil || !strings.Contains(err.Error(), "--permit-forward-local") {
		t.Fatalf("got %v", err)
	}
}

// bridgeTo negotiates a real bridge against a hand-driven target and returns the frames the bridge
// writes after ready.
func bridgeTo(t *testing.T) (*Conn, *rawPeer) {
	t.Helper()
	return fakeTarget(t, Options{Features: []string{ForwardLocal}}, []string{ForwardLocal})
}

// MCP messages go as one frame up to splitSize, and above it as parts of frameSize with more set on
// all but the last; the target reassembles them, multi-byte characters and escapes included.
func TestMCPFramesAndParts(t *testing.T) {
	bridge, peer := bridgeTo(t)
	mk := func(n int) jsonrpc.Message {
		return &jsonrpc.Request{Method: "test/n", Params: []byte(`"` + strings.Repeat("é世🙂\\n", n) + `"`)}
	}
	small := mk(10)
	big := mk(40 << 10)
	for _, m := range []jsonrpc.Message{small, big} {
		go bridge.Write(context.Background(), m)
	}
	var seen []jsonrpc.Message
	var buf []byte
	for len(seen) < 2 {
		f, err := peer.read()
		if err != nil {
			t.Fatal(err)
		}
		switch f.typ {
		case frameMCP:
			if len(f.payload) > splitSize || len(buf) != 0 {
				t.Fatalf("frameMCP of %d bytes, %d pending", len(f.payload), len(buf))
			}
			m, err := jsonrpc.DecodeMessage(f.payload)
			if err != nil {
				t.Fatal(err)
			}
			seen = append(seen, m)
		case frameMCPPart:
			if len(f.payload) == 0 || len(f.payload) > frameSize {
				t.Fatalf("part of %d bytes", len(f.payload))
			}
			buf = append(buf, f.payload...)
			if f.flags&flagMore == 0 {
				m, err := jsonrpc.DecodeMessage(buf)
				if err != nil {
					t.Fatal(err)
				}
				if len(buf) <= splitSize {
					t.Fatalf("a message of %d bytes was split", len(buf))
				}
				seen, buf = append(seen, m), nil
			}
		}
	}
	for _, m := range seen {
		if r := req(m); r.Method != "test/n" {
			t.Fatalf("message %+v", r)
		}
	}
	if len(req(seen[0]).Params) == len(req(seen[1]).Params) {
		t.Fatal("messages mixed up")
	}
}

// Stream data is raw bytes, not Base64.
func TestDataFramesAreRaw(t *testing.T) {
	bridge, peer := bridgeTo(t)
	ctx := context.Background()
	opened := make(chan error, 1)
	var conn interface {
		Write([]byte) (int, error)
	}
	go func() {
		c, err := bridge.Dial(ctx, KindForward, "localhost", 80, 1)
		conn = c
		opened <- err
	}()
	var id uint64
	for {
		f, err := peer.read()
		if err != nil {
			t.Fatal(err)
		}
		if f.typ == frameOpen {
			id = f.id
			if fr, err := decodeJSON(f); err != nil || fr.Kind != KindForward || fr.Host != "localhost" || fr.Port != 80 || fr.Forward != 1 {
				t.Fatalf("open %+v, %v", fr, err)
			}
			peer.write("open_result", Frame{ID: id})
			break
		}
	}
	if err := <-opened; err != nil {
		t.Fatal(err)
	}
	payload := []byte{0x00, 0xff, 0x80, 'A', 'B', 0x0a}
	go conn.Write(payload)
	for {
		f, err := peer.read()
		if err != nil {
			t.Fatal(err)
		}
		if f.typ == frameData {
			if f.id != id || !bytes.Equal(f.payload, payload) {
				t.Fatalf("data %+v", f)
			}
			return
		}
	}
}

// Frames that break the sequence rules end the session; pings are answered before ready.
func TestSequenceViolations(t *testing.T) {
	for _, tc := range []struct {
		name   string
		frames []frame
	}{
		{"data before ready", []frame{{typ: frameData, id: 2, payload: []byte{1}}}},
		{"open before ready", []frame{newFrame("open", Frame{ID: 2, Kind: KindForward, Forward: 1, Host: "h", Port: 1})}},
		{"mcp before ready", []frame{{typ: frameMCP, payload: []byte(`{"jsonrpc":"2.0","method":"x"}`)}}},
		{"mcp part before ready", []frame{{typ: frameMCPPart, payload: []byte(`{}`)}}},
		{"close before ready", []frame{newFrame("close", Frame{ID: 2})}},
		{"window before ready", []frame{{typ: frameWindow, id: 2, payload: u32(1)}}},
		{"report before ready", []frame{newFrame("limit", Frame{})}},
		{"second hello", []frame{newFrame("hello", Frame{Version: version})}},
		{"unknown stream data", []frame{{typ: frameReady}, {typ: frameData, id: 2, payload: []byte{1}}}},
		{"mcp inside parts", []frame{{typ: frameReady}, {typ: frameMCPPart, flags: flagMore, payload: []byte(`{"jsonrpc":`)}, {typ: frameMCP, payload: []byte(`{"jsonrpc":"2.0","method":"x"}`)}}},
		{"part that is not JSON-RPC", []frame{{typ: frameReady}, {typ: frameMCPPart, payload: []byte(`not json`)}}},
		{"mcp that is not JSON-RPC", []frame{{typ: frameReady}, {typ: frameMCP, payload: []byte(`{"id":`)}}},
		{"ack for nothing", []frame{{typ: frameAck, payload: u64(5)}}},
		{"report to a target", []frame{{typ: frameReady}, newFrame("limit", Frame{})}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			peer, errs, conns := connectTargetFrom(t, Options{Features: []string{ForwardLocal}})
			peer.hello(Frame{Version: version, Features: []string{ForwardLocal}})
			if _, err := peer.readHello(); err != nil {
				t.Fatal(err)
			}
			go io.Copy(io.Discard, peer.r) // the target's answers: ready, and whatever follows
			if tc.frames[0].typ == frameReady {
				// Complete the negotiation first so that the later frames meet an established session.
				peer.writeFrame(tc.frames[0])
				if err := <-errs; err != nil {
					t.Fatal(err)
				}
				c := (<-conns).(*Conn)
				for _, f := range tc.frames[1:] {
					peer.writeFrame(f)
				}
				select {
				case <-c.Done():
				case <-time.After(5 * time.Second):
					t.Fatal("the session stayed open")
				}
				return
			}
			for _, f := range tc.frames {
				peer.writeFrame(f)
			}
			select {
			case err := <-errs:
				if err == nil {
					t.Fatal("negotiation succeeded")
				}
			case <-time.After(5 * time.Second):
				// The target closes its end; the peer sees the end of the stream.
				t.Fatal("the negotiation went on")
			}
		})
	}
}

// Listen, ping and ack frames are accepted between hello and ready.
func TestFramesAllowedBeforeReady(t *testing.T) {
	peer, errs, conns := connectTargetFrom(t, Options{Features: []string{ForwardRemote}})
	peer.hello(Frame{Version: version, Features: []string{ForwardRemote}})
	if _, err := peer.readHello(); err != nil {
		t.Fatal(err)
	}
	peer.writeFrame(frame{typ: framePing, payload: u64(41)})
	f, err := peer.read()
	if err != nil || f.typ != framePong || binary.BigEndian.Uint64(f.payload) != 41 {
		t.Fatalf("pong %+v, %v", f, err)
	}
	answer := make(chan frame, 1)
	go func() { // the target answers ready before its negotiation returns
		f, _ := peer.read()
		answer <- f
	}()
	peer.writeFrame(frame{typ: frameReady})
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
	c := <-conns
	defer c.Close()
	if f := <-answer; f.typ != frameReady {
		t.Fatalf("answer %+v", f)
	}
}

// Unlike the target of a plain connection, a Target above a TrackRequests counts requests of both.
func TestTrackRequestsOverTarget(t *testing.T) {
	for _, lead := range []string{"", " ", "\n\n"} {
		if out, n := runToEOFWith(t, EOFOptions{Finish: true}, lead); n != 0 || !strings.Contains(out, `"result":"done"`) {
			t.Errorf("finish, lead %q: unanswered %d, output %q", lead, n, out)
		}
		if out, n := runToEOFWith(t, EOFOptions{}, lead); n == 0 || strings.Contains(out, `"result":"done"`) {
			t.Errorf("default, lead %q: unanswered %d, output %q", lead, n, out)
		}
	}
}

// TrackRequests above Target counts the requests of an MCP session carried by the channel.
func TestTrackRequestsOverChannel(t *testing.T) {
	a, b := NewPipeTransports()
	tracked := TrackRequests(Target(a, Options{Features: []string{ForwardLocal}}), EOFOptions{})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	done := make(chan mcp.Connection, 1)
	go func() {
		c, err := tracked.Connect(ctx)
		if err != nil {
			t.Error(err)
		}
		done <- c
	}()
	bridge, err := Client(b, Options{Features: []string{ForwardLocal}}).Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()
	target := <-done
	defer target.Close()
	if err := bridge.Write(ctx, &jsonrpc.Request{ID: mustID(t, 7), Method: "ping"}); err != nil {
		t.Fatal(err)
	}
	if _, err := target.Read(ctx); err != nil {
		t.Fatal(err)
	}
	if tracked.Unanswered() != 1 {
		t.Fatalf("unanswered %d", tracked.Unanswered())
	}
	if err := target.Write(ctx, &jsonrpc.Response{ID: mustID(t, 7), Result: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	if tracked.Unanswered() != 0 {
		t.Fatalf("unanswered %d after the response", tracked.Unanswered())
	}
}

func mustID(t *testing.T, n int64) jsonrpc.ID {
	t.Helper()
	id, err := jsonrpc.MakeID(float64(n))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// A wrong byte stream under the channel is refused with a clear error.
func TestOpenStreamRequiresBytes(t *testing.T) {
	st, _ := mcp.NewInMemoryTransports()
	for _, tr := range []mcp.Transport{Client(st, Options{}), Target(st, Options{})} {
		if _, err := tr.Connect(context.Background()); err == nil || !strings.Contains(err.Error(), "requires a byte stream") {
			t.Errorf("got %v", err)
		}
	}
}
