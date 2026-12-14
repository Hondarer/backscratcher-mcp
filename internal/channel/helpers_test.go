package channel

import (
	"bufio"
	"context"
	"io"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// hookTransport is a StreamTransport whose stream calls before for every write the channel makes
// (one write per frame: the channel flushes after each frame), then writes it.
type hookTransport struct {
	base   mcp.Transport
	before func(p []byte)
	// after runs after the write returned.
	after func(p []byte)
	// onClose runs when the stream closes.
	onClose func()
}

func (h hookTransport) OpenStream(ctx context.Context) (io.ReadWriteCloser, error) {
	s, err := openStream(ctx, h.base)
	if err != nil {
		return nil, err
	}
	return &hookStream{ReadWriteCloser: s, before: h.before, after: h.after, onClose: h.onClose}, nil
}

type hookStream struct {
	io.ReadWriteCloser
	before  func(p []byte)
	after   func(p []byte)
	onClose func()
	once    sync.Once
}

func (s *hookStream) Write(p []byte) (int, error) {
	if s.before != nil {
		s.before(p)
	}
	n, err := s.ReadWriteCloser.Write(p)
	if s.after != nil {
		s.after(p)
	}
	return n, err
}

func (s *hookStream) Close() error {
	s.once.Do(func() {
		if s.onClose != nil {
			s.onClose()
		}
	})
	return s.ReadWriteCloser.Close()
}

// rawPeer speaks the wire protocol by hand, so that tests can send frames a real peer never would.
type rawPeer struct {
	wmu sync.Mutex // serializes writes: a test and a helper goroutine may both write
	s   io.ReadWriteCloser
	r   *bufio.Reader
	w   *bufio.Writer
	buf []byte
}

func newRawPeer(t testing.TB, base mcp.Transport) *rawPeer {
	t.Helper()
	s, err := openStream(context.Background(), base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return &rawPeer{s: s, r: bufio.NewReader(s), w: bufio.NewWriter(s)}
}

// preamble writes the 8-byte preamble.
func (p *rawPeer) preamble() error {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	_, err := p.w.Write(magicV3[:])
	if err != nil {
		return err
	}
	return p.w.Flush()
}

// hello writes the preamble and a hello frame.
func (p *rawPeer) hello(f Frame) error {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	if _, err := p.w.Write(magicV3[:]); err != nil {
		return err
	}
	return writeWire(p.w, newFrame("hello", f))
}

// write sends a control frame of the given kind.
func (p *rawPeer) write(kind string, f Frame) error { return p.writeFrame(newFrame(kind, f)) }

func (p *rawPeer) writeFrame(f frame) error {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	return writeWire(p.w, f)
}

// writeBytes sends bytes as they are.
func (p *rawPeer) writeBytes(b []byte) error {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	if _, err := p.w.Write(b); err != nil {
		return err
	}
	return p.w.Flush()
}

// readHello reads the preamble and the hello frame.
func (p *rawPeer) readHello() (Frame, error) {
	var pre [8]byte
	if _, err := io.ReadFull(p.r, pre[:]); err != nil {
		return Frame{}, err
	}
	if err := checkPreamble(pre); err != nil {
		return Frame{}, err
	}
	f, err := readWire(p.r, &p.buf)
	if err != nil {
		return Frame{}, err
	}
	return expectHello(f)
}

// read returns the next frame; its payload is copied.
func (p *rawPeer) read() (frame, error) {
	f, err := readWire(p.r, &p.buf)
	f.payload = append([]byte(nil), f.payload...)
	return f, err
}

// Connect makes hookTransport an mcp.Transport; the channel prefers OpenStream.
func (h hookTransport) Connect(ctx context.Context) (mcp.Connection, error) {
	s, err := h.OpenStream(ctx)
	if err != nil {
		return nil, err
	}
	return (&mcp.IOTransport{Reader: s, Writer: s}).Connect(ctx)
}
