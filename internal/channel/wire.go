package channel

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Frame types of protocol v3. Every frame is a 16-byte big-endian header (type, flags, reserved,
// stream ID, payload length) followed by the payload.
const (
	frameHello        byte = 0x01
	frameReady        byte = 0x02
	frameMCP          byte = 0x03
	frameMCPPart      byte = 0x04
	frameOpen         byte = 0x05
	frameOpenResult   byte = 0x06
	frameData         byte = 0x07
	frameWindow       byte = 0x08
	frameHalfClose    byte = 0x09
	frameClose        byte = 0x0A
	frameListen       byte = 0x0B
	frameListenResult byte = 0x0C
	frameUnlisten     byte = 0x0D
	frameAck          byte = 0x0E
	frameReport       byte = 0x0F
	framePing         byte = 0x10
	framePong         byte = 0x11

	frameLast = framePong
)

// flagMore on an MCP part tells that the message continues in the next part.
const flagMore byte = 0x01

// magicV3 starts the byte stream of each direction. Its first byte cannot start a JSON text, so the
// target tells the channel from plain MCP by one byte.
var magicV3 = [8]byte{0x00, 'B', 'S', 'C', 'H', version, 0x00, 0x00}

// frame is one message of the channel.
type frame struct {
	typ     byte
	flags   byte
	id      uint64
	payload []byte
	// pieces, on an MCP frame, are the frames of the message already cut into parts and
	// compressed (see compression.compressMCP); the writer sends them in place of the frame.
	pieces []frame
}

func (f frame) wireSize() int { return frameHeaderSize + len(f.payload) }

// rule is what the header of a frame type must satisfy.
type rule struct {
	stream   bool // the frame belongs to a stream (ID > 0); otherwise to the channel (ID == 0)
	min, max int  // payload length bounds
}

var rules = [frameLast + 1]rule{
	frameHello:        {false, 1, maxControlPayload},
	frameReady:        {false, 0, 0},
	frameMCP:          {false, 1, maxMessage},
	frameMCPPart:      {false, 1, frameSize},
	frameOpen:         {true, 1, maxControlPayload},
	frameOpenResult:   {true, 0, maxControlPayload},
	frameData:         {true, 1, frameSize},
	frameWindow:       {true, 4, 4},
	frameHalfClose:    {true, 0, 0},
	frameClose:        {true, 0, maxControlPayload},
	frameListen:       {false, 1, maxControlPayload},
	frameListenResult: {false, 1, maxControlPayload},
	frameUnlisten:     {false, 1, maxControlPayload},
	frameAck:          {false, 8, 8},
	frameReport:       {false, 1, maxControlPayload},
	framePing:         {false, 8, 8},
	framePong:         {false, 8, 8},
}

// immediate frames bypass the in-flight limit and are counted neither in flight nor by the receiver.
func immediate(typ byte) bool { return typ == frameAck || typ == framePing || typ == framePong }

// errProtocol marks a violation of the wire protocol (as opposed to a closed connection).
type errProtocol struct{ msg string }

func (e *errProtocol) Error() string { return e.msg }

func protocolf(format string, args ...any) error {
	return &errProtocol{fmt.Sprintf(format, args...)}
}

// checkHeader validates the header fields of a frame.
func checkHeader(typ, flags byte, reserved uint16, id uint64, n uint32) error {
	if typ == 0 || typ > frameLast {
		return protocolf("unknown frame type %#x", typ)
	}
	if reserved != 0 {
		return protocolf("nonzero reserved field in frame type %#x", typ)
	}
	var allowed byte
	switch typ {
	case frameMCP, frameData:
		allowed = flagCompressed
	case frameMCPPart:
		allowed = flagMore | flagCompressed
	}
	if flags&^allowed != 0 {
		return protocolf("invalid flags %#x in frame type %#x", flags, typ)
	}
	r := rules[typ]
	if r.stream != (id > 0) {
		return protocolf("invalid stream ID %d in frame type %#x", id, typ)
	}
	if uint64(n) < uint64(r.min) || uint64(n) > uint64(r.max) {
		return protocolf("invalid payload length %d in frame type %#x", n, typ)
	}
	return nil
}

func putHeader(h *[frameHeaderSize]byte, f frame) {
	h[0], h[1] = f.typ, f.flags
	h[2], h[3] = 0, 0
	binary.BigEndian.PutUint64(h[4:], f.id)
	binary.BigEndian.PutUint32(h[12:], uint32(len(f.payload)))
}

// writeWire writes f to w and flushes it, so that a frame of at most ioBufferSize bytes, header
// included, is one write for a link that writes through.
func writeWire(w *bufio.Writer, f frame) error {
	var h [frameHeaderSize]byte
	putHeader(&h, f)
	if _, err := w.Write(h[:]); err != nil {
		return err
	}
	if len(f.payload) > 0 {
		if _, err := w.Write(f.payload); err != nil {
			return err
		}
	}
	return w.Flush()
}

// readWire reads one frame. buf is reused for the payload when it is large enough; the payload is
// valid until the next call that uses buf.
func readWire(r io.Reader, buf *[]byte) (frame, error) {
	var h [frameHeaderSize]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return frame{}, err
	}
	f := frame{typ: h[0], flags: h[1], id: binary.BigEndian.Uint64(h[4:])}
	n := binary.BigEndian.Uint32(h[12:])
	if err := checkHeader(h[0], h[1], binary.BigEndian.Uint16(h[2:]), f.id, n); err != nil {
		return frame{}, err
	}
	if n == 0 {
		return f, nil
	}
	var p []byte
	if n <= splitSize {
		if int(n) > cap(*buf) {
			*buf = make([]byte, splitSize)
		}
		p = (*buf)[:n]
	} else {
		p = make([]byte, n)
	}
	if _, err := io.ReadFull(r, p); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return frame{}, err
	}
	f.payload = p
	return f, nil
}

// checkPreamble validates the 8 bytes that start a channel stream.
func checkPreamble(b [8]byte) error {
	if b == magicV3 {
		return nil
	}
	if string(b[:5]) == string(magicV3[:5]) && b[5] != version {
		return fmt.Errorf("unsupported channel wire version %d; update backscratcher on both ends", b[5])
	}
	return errors.New("invalid channel preamble; update backscratcher on both ends")
}

// jsonTypes maps the control kinds used inside the package to frame types.
var jsonTypes = map[string]byte{
	"hello":         frameHello,
	"open":          frameOpen,
	"open_result":   frameOpenResult,
	"close":         frameClose,
	"listen":        frameListen,
	"listen_result": frameListenResult,
	"unlisten":      frameUnlisten,
	"limit":         frameReport,
	"auth_failed":   frameReport,
}

// newFrame builds the frame for a control kind: ready and half_close have no payload, the others
// carry f as JSON. The stream ID goes in the header (reports keep it in the payload).
func newFrame(kind string, f Frame) frame {
	switch kind {
	case "ready":
		return frame{typ: frameReady}
	case "half_close":
		return frame{typ: frameHalfClose, id: f.ID}
	}
	typ, ok := jsonTypes[kind]
	if !ok {
		panic("channel: unknown frame kind " + kind)
	}
	out := frame{typ: typ}
	switch typ {
	case frameOpen, frameOpenResult, frameClose:
		out.id, f.ID = f.ID, 0
	case frameReport:
		f.Report = kind
	default:
		f.ID = 0
	}
	// A successful open_result and a normal close carry no payload. A successful
	// open_result may still carry an audit note (Reason); that note is the payload.
	// A peer that does not know the field ignores it, so the result stays a success.
	if (typ == frameClose && f.Error == "") || (typ == frameOpenResult && f.Error == "" && f.Reason == "") {
		return out
	}
	out.payload, _ = json.Marshal(f) // Frame holds only plain fields: marshaling cannot fail
	return out
}

// decodeJSON parses the JSON payload of a control frame.
func decodeJSON(f frame) (Frame, error) {
	var out Frame
	if len(f.payload) > 0 {
		if err := json.Unmarshal(f.payload, &out); err != nil {
			return out, protocolf("invalid payload in frame type %#x", f.typ)
		}
	}
	if rules[f.typ].stream {
		out.ID = f.id
	}
	return out, nil
}

func u64(n uint64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, n)
	return b
}

func u32(n uint32) []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, n)
	return b
}
