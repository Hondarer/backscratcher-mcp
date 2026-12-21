package channel

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"sync"
	"testing"
)

// wireCounts are the bytes that went through a wireCounter: all of them, and the frame payloads by
// kind. The rest of link is frame headers and the payloads of the other frames.
type wireCounts struct {
	link     int64 // every byte, as Meter.Written counts them
	mcp      int64 // payloads of MCP frames, whole or in parts
	forward  int64 // DATA payloads of KindForward streams
	transfer int64 // DATA payloads of KindTransfer streams
}

func (a wireCounts) sub(b wireCounts) wireCounts {
	return wireCounts{a.link - b.link, a.mcp - b.mcp, a.forward - b.forward, a.transfer - b.transfer}
}

// wireCounter passes the bytes of one direction of a channel on to w and counts the payloads of the
// frames in them. It counts a byte when w has taken it, in whatever pieces the frames arrive, so
// the payloads are never more than link. It knows the streams opened in the same direction.
type wireCounter struct {
	w io.Writer

	mu      sync.Mutex
	n       wireCounts
	err     error // the first violation of the frame format; nothing but link is counted after it
	started bool  // the preamble, if there is one, is known to start or to be absent
	skip    int   // bytes of the preamble still to come
	head    []byte
	typ     byte   // type of the frame whose payload is passing
	id      uint64 // its stream
	left    int    // bytes of its payload still to come
	open    []byte // payload of an OPEN frame so far
	kinds   map[uint64]string
}

func newWireCounter(w io.Writer) *wireCounter {
	return &wireCounter{w: w, kinds: map[uint64]string{}}
}

func (c *wireCounter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n.link += int64(n)
	c.parse(p[:n])
	return n, err
}

// counts returns all counts at one moment, and the error that stopped the counting by kind.
func (c *wireCounter) counts() (wireCounts, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n, c.err
}

func (c *wireCounter) parse(p []byte) {
	for len(p) > 0 && c.err == nil {
		if !c.started {
			c.started = true
			if p[0] == magicV3[0] { // no frame type is 0
				c.skip = len(magicV3)
			}
		}
		if c.skip > 0 {
			n := min(c.skip, len(p))
			c.skip, p = c.skip-n, p[n:]
			continue
		}
		if c.left == 0 {
			n := min(frameHeaderSize-len(c.head), len(p))
			c.head, p = append(c.head, p[:n]...), p[n:]
			if len(c.head) == frameHeaderSize {
				c.header()
			}
			continue
		}
		n := min(c.left, len(p))
		c.payload(p[:n])
		c.left, p = c.left-n, p[n:]
		if c.left == 0 && c.typ == frameOpen {
			var f Frame
			c.err = json.Unmarshal(c.open, &f)
			c.kinds[c.id] = f.Kind
		}
	}
}

func (c *wireCounter) header() {
	h := c.head
	n := binary.BigEndian.Uint32(h[12:])
	c.typ, c.id, c.left = h[0], binary.BigEndian.Uint64(h[4:]), int(n)
	c.err = checkHeader(h[0], h[1], binary.BigEndian.Uint16(h[2:]), c.id, n)
	c.head, c.open = h[:0], c.open[:0]
}

func (c *wireCounter) payload(p []byte) {
	switch c.typ {
	case frameMCP, frameMCPPart:
		c.n.mcp += int64(len(p))
	case frameOpen:
		c.open = append(c.open, p...)
	case frameData:
		switch c.kinds[c.id] {
		case KindForward:
			c.n.forward += int64(len(p))
		case KindTransfer:
			c.n.transfer += int64(len(p))
		}
	}
}

// The counter gives the same counts however the frames are cut into writes, and a frame that is
// still passing counts as far as it has passed.
func TestWireCounter(t *testing.T) {
	var frames bytes.Buffer
	add := func(f frame) {
		var h [frameHeaderSize]byte
		putHeader(&h, f)
		frames.Write(h[:])
		frames.Write(f.payload)
	}
	add(newFrame("hello", Frame{Version: version}))
	add(newFrame("ready", Frame{}))
	add(newFrame("open", Frame{ID: 1, Kind: KindForward, Host: "localhost", Port: 80}))
	add(newFrame("open", Frame{ID: 3, Kind: KindTransfer}))
	add(newFrame("open", Frame{ID: 5, Kind: KindSOCKS, Host: "localhost", Port: 80}))
	add(frame{typ: frameData, id: 1, payload: make([]byte, 1000)})
	add(frame{typ: frameMCP, payload: make([]byte, 200)})
	add(frame{typ: frameMCPPart, flags: flagMore, payload: make([]byte, 3000)})
	add(frame{typ: frameData, id: 3, payload: make([]byte, 500)})
	add(frame{typ: frameWindow, id: 1, payload: u32(7)})
	add(frame{typ: frameMCPPart, payload: make([]byte, 30)})
	add(frame{typ: frameData, id: 5, payload: make([]byte, 90)}) // of neither kind
	add(frame{typ: frameAck, payload: u64(9)})
	add(newFrame("half_close", Frame{ID: 1}))
	add(frame{typ: frameData, id: 3, payload: make([]byte, 50)})
	// The last frame stops 40 bytes into its payload.
	var h [frameHeaderSize]byte
	putHeader(&h, frame{typ: frameData, id: 1, payload: make([]byte, 100)})
	frames.Write(h[:])
	frames.Write(make([]byte, 40))

	withMagic := append(magicV3[:], frames.Bytes()...)
	for name, wire := range map[string][]byte{"preamble": withMagic, "no preamble": frames.Bytes()} {
		want := wireCounts{link: int64(len(wire)), mcp: 3230, forward: 1040, transfer: 550}
		for _, size := range []int{1, 7, frameHeaderSize, 1001, len(wire)} {
			var out bytes.Buffer
			c, m := newWireCounter(&out), new(Meter)
			w := m.Wrap(c)
			for p := wire; len(p) > 0; {
				n := min(size, len(p))
				if _, err := w.Write(p[:n]); err != nil {
					t.Fatal(err)
				}
				p = p[n:]
			}
			got, err := c.counts()
			if err != nil || got != want || m.Written() != got.link {
				t.Errorf("%s, writes of %d bytes: %+v, %v, meter %d; want %+v", name, size, got, err, m.Written(), want)
			}
			if !bytes.Equal(out.Bytes(), wire) {
				t.Errorf("%s, writes of %d bytes: the bytes passed on differ", name, size)
			}
		}
	}

	// Only the bytes that the link took count.
	short := newWireCounter(writerFunc(func(p []byte) (int, error) { return frameHeaderSize + 10, io.ErrClosedPipe }))
	putHeader(&h, frame{typ: frameMCP, payload: make([]byte, 100)})
	short.Write(append(h[:], make([]byte, 100)...))
	if got, err := short.counts(); err != nil || got != (wireCounts{link: frameHeaderSize + 10, mcp: 10}) {
		t.Errorf("short write: %+v, %v", got, err)
	}

	// Bytes that are not frames are reported.
	bad := newWireCounter(io.Discard)
	bad.Write(bytes.Repeat([]byte{0xff}, 64))
	if got, err := bad.counts(); err == nil || got != (wireCounts{link: 64}) {
		t.Errorf("invalid header: %+v, %v", got, err)
	}
}
