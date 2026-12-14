package channel

import (
	"context"
	"errors"
	"io"
	"os"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type transport struct {
	base   mcp.Transport
	opt    Options
	bridge bool
}

// Client wraps the bridge's connection to the target. Use it only when at least one feature is requested.
func Client(base mcp.Transport, opt Options) mcp.Transport {
	return &transport{base: base, opt: opt, bridge: true}
}

// Target wraps the target's stdio connection. It inspects the first byte: ordinary MCP passes
// through unchanged unless the HTTP proxy or remote DNS is enabled, which requires the bridge's
// channel preamble.
func Target(base mcp.Transport, opt Options) mcp.Transport {
	return &transport{base: base, opt: opt}
}

// StreamTransport opens a raw bidirectional byte stream for the binary channel.
type StreamTransport interface {
	OpenStream(ctx context.Context) (io.ReadWriteCloser, error)
}

var errNeedStream = errors.New("channel transport requires a byte stream (StreamTransport, *mcp.IOTransport, or *mcp.StdioTransport)")

// openStream returns the byte stream under base.
func openStream(ctx context.Context, base mcp.Transport) (io.ReadWriteCloser, error) {
	switch b := base.(type) {
	case StreamTransport:
		return b.OpenStream(ctx)
	case *mcp.IOTransport:
		return &ioStream{r: b.Reader, w: b.Writer}, nil
	case *mcp.StdioTransport:
		return &ioStream{r: io.NopCloser(os.Stdin), w: nopWriteCloser{os.Stdout}}, nil
	}
	return nil, errNeedStream
}

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

// ioStream joins a reader and a writer into one stream. Close closes both, once.
type ioStream struct {
	r    io.ReadCloser
	w    io.WriteCloser
	once sync.Once
	err  error
}

func (s *ioStream) Read(p []byte) (int, error)  { return s.r.Read(p) }
func (s *ioStream) Write(p []byte) (int, error) { return s.w.Write(p) }
func (s *ioStream) Close() error {
	s.once.Do(func() {
		s.err = s.w.Close()
		if err := s.r.Close(); s.err == nil {
			s.err = err
		}
	})
	return s.err
}

// pipeTransport is one end of NewPipeTransports.
type pipeTransport struct {
	r *io.PipeReader
	w *io.PipeWriter
}

// NewPipeTransports returns two transports connected by pipes. Each is a StreamTransport for the
// channel and an mcp.Transport for plain MCP, so tests can use them for either.
func NewPipeTransports() (mcp.Transport, mcp.Transport) {
	aR, aW := io.Pipe()
	bR, bW := io.Pipe()
	return &pipeTransport{r: bR, w: aW}, &pipeTransport{r: aR, w: bW}
}

func (p *pipeTransport) stream() *ioStream { return &ioStream{r: p.r, w: p.w} }

// OpenStream implements StreamTransport.
func (p *pipeTransport) OpenStream(context.Context) (io.ReadWriteCloser, error) {
	return p.stream(), nil
}

// Connect implements mcp.Transport.
func (p *pipeTransport) Connect(ctx context.Context) (mcp.Connection, error) {
	return (&mcp.IOTransport{Reader: p.r, Writer: p.w}).Connect(ctx)
}
