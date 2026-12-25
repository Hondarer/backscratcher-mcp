package channel

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

// Incoming is a stream opened by the peer, waiting for Accept or Reject.
type Incoming struct {
	ID      uint64
	Kind    string
	Host    string
	Port    int
	Forward uint64
	// DenyCIDRs are CIDR rules the opener asks this side to enforce on the address it
	// connects to. Only local forwards and SOCKS set them. Empty means no extra deny.
	DenyCIDRs []string
	// note is sent on a successful open_result as Frame.Reason. A rejection does not send it.
	note string
	s    *stream
}

// SetOpenReason records an audit note sent with a successful Accept. Set it before Accept
// or Answer. A rejection does not send it.
func (in *Incoming) SetOpenReason(reason string) {
	if in != nil {
		in.note = reason
	}
}

// DialOptions opens a stream. DenyCIDRs is sent only for a local forward or SOCKS dial;
// the target enforces those CIDRs on the address it connects to.
type DialOptions struct {
	Kind      string
	Host      string
	Port      int
	Forward   uint64
	DenyCIDRs []string
}

// Accept confirms the stream and returns it as a connection.
func (in *Incoming) Accept() (net.Conn, error) {
	if err := in.s.mux.send("open_result", Frame{ID: in.ID, Reason: in.note}); err != nil {
		in.s.stop()
		return nil, err
	}
	return &streamConn{s: in.s}, nil
}

// Reject refuses the stream with a fixed code.
func (in *Incoming) Reject(code string) {
	in.s.mux.send("open_result", Frame{ID: in.ID, Error: code})
	in.s.stop()
}

// Dial opens a stream to the peer. Failures reported by the peer are *Error values.
func (c *Conn) Dial(ctx context.Context, kind, host string, port int, forward uint64) (net.Conn, error) {
	return c.DialOptions(ctx, DialOptions{Kind: kind, Host: host, Port: port, Forward: forward})
}

// DialOptions opens a stream described by opt. Failures reported by the peer are *Error values.
func (c *Conn) DialOptions(ctx context.Context, opt DialOptions) (net.Conn, error) {
	select {
	case <-c.ready:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.ctx.Done():
		return nil, io.ErrClosedPipe
	}
	c.openMu.Lock()
	if err := ctx.Err(); err != nil {
		c.openMu.Unlock()
		return nil, err
	}
	c.opened++
	id := 2 * c.opened
	if c.bridge {
		id--
	}
	c.lastOwn.Store(id)
	s, err := c.newStream(id, opt.Kind, false)
	if err != nil {
		c.openMu.Unlock()
		return nil, ErrLimit
	}
	err = c.queueContext(ctx, newFrame("open", Frame{ID: id, Host: opt.Host, Port: opt.Port, Kind: opt.Kind, Forward: opt.Forward, DenyCIDRs: opt.DenyCIDRs}), false)
	c.openMu.Unlock()
	if err != nil {
		s.stop()
		c.emit("close", Frame{ID: id})
		return nil, err
	}
	select {
	case err = <-s.opened:
		if err != nil {
			s.stop()
			return nil, err
		}
		return &streamConn{s: s}, nil
	case <-ctx.Done():
		s.stop()
		c.emit("close", Frame{ID: id})
		return nil, ctx.Err()
	case <-s.closed:
		return nil, io.ErrClosedPipe
	}
}

type stream struct {
	id                           uint64
	kind                         string
	mux                          *Conn
	appR, appW, pipeR, pipeW     net.Conn
	flowMu                       sync.Mutex
	writeMu                      sync.Mutex
	sent                         atomic.Uint64
	written                      uint64
	ack                          chan struct{}
	recvCredit, sendCredit       int
	pendingWindow                int // credit to return to the peer; guarded by mux.ctlMu
	receivedEOF                  bool
	peerClosed                   bool
	aborted                      bool          // the peer's close carried an error (CodeAborted)
	drained                      bool          // receive has delivered EOF to the application
	peerGone                     chan struct{} // closed when the peer closes the stream
	closeClaimed                 atomic.Bool   // one caller owns the close frame
	established                  bool
	writeDeadline                time.Time
	deadlineWake                 chan struct{}
	recvWake                     chan struct{}
	recvBuffer                   []byte
	recvHead, recvTail, buffered int
	credit                       chan int
	opened                       chan error
	openReason                   string // set before opened is sent; read after Dial returns
	closed                       chan struct{}
	once                         sync.Once
	cancel                       context.CancelFunc
	networkCtx                   context.Context
	networkCancel                context.CancelFunc
}

// newStream registers a stream; peer-initiated streams start established, own streams wait for open_result.
// A stream is refused beyond MaxStreams in all; beyond MaxNonDNSStreams of the kinds other than
// KindDNS, which leaves ReservedDNSStreams for name resolution; and beyond MaxTransferStreams of
// KindTransfer.
func (c *Conn) newStream(id uint64, kind string, established bool) (*stream, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.streams) >= MaxStreams {
		return nil, errors.New("connection limit reached")
	}
	if kind != KindDNS {
		var nonDNS, transfers int
		for _, o := range c.streams {
			if o.kind != KindDNS {
				nonDNS++
			}
			if o.kind == KindTransfer {
				transfers++
			}
		}
		if kind != KindDNS && nonDNS >= MaxNonDNSStreams {
			return nil, errors.New("connection limit reached")
		}
		if kind == KindTransfer && transfers >= MaxTransferStreams {
			return nil, errors.New("transfer limit reached")
		}
	}
	if _, ok := c.streams[id]; ok {
		return nil, errors.New("duplicate connection")
	}
	a, b := net.Pipe()
	d, e := net.Pipe()
	ctx, cancel := context.WithCancel(c.ctx)
	networkCtx, networkCancel := context.WithCancel(c.ctx)
	s := &stream{kind: kind, established: established, networkCtx: networkCtx, networkCancel: networkCancel, id: id, mux: c, appR: a, pipeW: b, appW: d, pipeR: e, recvCredit: windowSize, sendCredit: windowSize, recvWake: make(chan struct{}, 1), recvBuffer: make([]byte, windowSize), credit: make(chan int, 1), deadlineWake: make(chan struct{}, 1), ack: make(chan struct{}, 1), opened: make(chan error, 1), closed: make(chan struct{}), peerGone: make(chan struct{}), cancel: cancel}
	s.credit <- windowSize
	c.streams[id] = s
	go s.receive(ctx)
	go s.transmit(ctx)
	return s, nil
}
func (s *stream) stopPipes() {
	s.once.Do(func() {
		close(s.closed)
		s.cancel()
		s.networkCancel()
		s.appR.Close()
		s.appW.Close()
		s.pipeR.Close()
		s.pipeW.Close()
	})
}

func (s *stream) releaseSlot() {
	s.mux.mu.Lock()
	if s.mux.streams[s.id] == s {
		delete(s.mux.streams, s.id)
	}
	s.mux.mu.Unlock()
}

func (s *stream) stop() {
	s.stopPipes()
	s.releaseSlot()
}

// release frees the stream's slot once the peer has closed it and the application has read all the
// data received before. The application's side of the stream stays usable until it closes it.
func (s *stream) release() {
	s.cancel()
	s.releaseSlot()
}

// writeErr is the error of a write on a stream that the peer closed.
func (s *stream) writeErr() error {
	s.flowMu.Lock()
	defer s.flowMu.Unlock()
	if s.aborted {
		return ErrAborted
	}
	return io.ErrClosedPipe
}

func (s *stream) wake() {
	select {
	case s.recvWake <- struct{}{}:
	default:
	}
}
func (s *stream) receive(ctx context.Context) {
	buf := make([]byte, frameSize)
	for {
		s.flowMu.Lock()
		n := min(len(buf), s.buffered)
		first := min(n, windowSize-s.recvHead)
		copy(buf[:first], s.recvBuffer[s.recvHead:s.recvHead+first])
		copy(buf[first:n], s.recvBuffer[:n-first])
		s.recvHead = (s.recvHead + n) % windowSize
		s.buffered -= n
		eof := s.receivedEOF
		s.flowMu.Unlock()
		if n > 0 {
			if _, err := s.pipeW.Write(buf[:n]); err != nil {
				s.stop()
				return
			}
			s.flowMu.Lock()
			s.recvCredit += n
			gone := s.peerClosed
			s.flowMu.Unlock()
			if !gone {
				s.mux.grant(s, n)
			}
		} else if eof {
			s.pipeW.Close()
			s.flowMu.Lock()
			s.drained = true
			gone := s.peerClosed
			s.flowMu.Unlock()
			if gone {
				s.release()
			}
			return
		} else {
			select {
			case <-s.recvWake:
			case <-ctx.Done():
				return
			}
		}
	}
}
func (s *stream) transmit(ctx context.Context) {
	buf := make([]byte, frameSize)
	for {
		s.flowMu.Lock()
		credit := s.sendCredit
		s.flowMu.Unlock()
		if credit == 0 {
			select {
			case <-s.credit:
				continue
			case <-ctx.Done():
				return
			}
		}
		n, err := s.pipeR.Read(buf[:min(frameSize, credit)])
		if n > 0 {
			s.flowMu.Lock()
			s.sendCredit -= n
			s.flowMu.Unlock()
			if s.mux.sendData(s.id, buf[:n]) != nil {
				return
			}
			s.sent.Add(uint64(n))
			select {
			case s.ack <- struct{}{}:
			default:
			}

		}
		if err != nil {
			// EOF means CloseWrite, or Close, which stops the stream first and sends a close frame of
			// its own; only CloseWrite sends half_close. A half_close ahead of the close would let the
			// peer read a normal end before it learns that the stream was aborted.
			select {
			case <-s.closed:
				return
			default:
			}
			if err == io.EOF {
				s.mux.send("half_close", Frame{ID: s.id})
			}
			return
		}
	}
}

type streamConn struct{ s *stream }

// OpenReason returns the audit note the peer sent on a successful open, or "" when c is
// not a stream opened by Dial or the peer sent none.
func OpenReason(c net.Conn) string {
	sc, ok := c.(*streamConn)
	if !ok || sc == nil || sc.s == nil {
		return ""
	}
	return sc.s.openReason
}

// Read returns the received data and then io.EOF, or ErrAborted when the peer aborted the stream.
func (s *streamConn) Read(b []byte) (int, error) {
	n, err := s.s.appR.Read(b)
	if err == io.EOF {
		s.s.flowMu.Lock()
		if s.s.aborted {
			err = ErrAborted
		}
		s.s.flowMu.Unlock()
	}
	return n, err
}
func (s *streamConn) Write(b []byte) (int, error) {
	s.s.writeMu.Lock()
	defer s.s.writeMu.Unlock()
	n, err := s.s.appW.Write(b)
	if err != nil {
		select {
		case <-s.s.peerGone:
			return n, s.s.writeErr()
		default:
		}
	}
	s.s.written += uint64(n)
	for s.s.sent.Load() < s.s.written {
		s.s.flowMu.Lock()
		deadline := s.s.writeDeadline
		s.s.flowMu.Unlock()
		var timer *time.Timer
		var expired <-chan time.Time
		if !deadline.IsZero() {
			timer = time.NewTimer(time.Until(deadline))
			expired = timer.C
		}
		select {
		case <-expired:
			return n, os.ErrDeadlineExceeded
		case <-s.s.deadlineWake:

		case <-s.s.ack:
		case <-s.s.peerGone:
			// transmit has taken all of b, as with a socket write the kernel accepted, so the write
			// succeeds; only bytes it can no longer take fail (appW.Write above).
			if timer != nil {
				timer.Stop()
			}
			return n, err
		case <-s.s.closed:
			if timer != nil {
				timer.Stop()
			}
			return n, io.ErrClosedPipe
		case <-s.s.mux.ctx.Done():
			if timer != nil {
				timer.Stop()
			}
			return n, io.ErrClosedPipe
		}
		if timer != nil {
			timer.Stop()
		}
	}
	return n, err
}
func (s *streamConn) CloseWrite() error    { return s.s.appW.Close() }
func (s *streamConn) CloseRead() error     { return s.s.appR.Close() }
func (s *streamConn) LocalAddr() net.Addr  { return s.s.appR.LocalAddr() }
func (s *streamConn) RemoteAddr() net.Addr { return s.s.appW.RemoteAddr() }
func (s *streamConn) SetDeadline(t time.Time) error {
	s.SetReadDeadline(t)
	return s.SetWriteDeadline(t)
}
func (s *streamConn) SetReadDeadline(t time.Time) error { return s.s.appR.SetReadDeadline(t) }
func (s *streamConn) SetWriteDeadline(t time.Time) error {
	s.s.flowMu.Lock()
	s.s.writeDeadline = t
	s.s.flowMu.Unlock()
	select {
	case s.s.deadlineWake <- struct{}{}:
	default:
	}
	return s.s.appW.SetWriteDeadline(t)
}
func (s *streamConn) Close() error { return s.s.close("") }

// Abort closes the stream and tells the peer that it was cut off rather than ended normally: the peer's
// Read returns ErrAborted after the data received before.
func (s *streamConn) Abort() error { return s.s.close(CodeAborted) }

// close stops the stream and sends one close frame, with code as its error.
func (s *stream) close(code string) error {
	// Claim the frame before stop wakes the reverse copy, whose Close could
	// otherwise turn an Abort into a normal end. Queue the close frame before
	// freeing the local slot so a subsequent Dial cannot race its open ahead of close.
	send := s.closeClaimed.CompareAndSwap(false, true)
	s.stopPipes()
	if hook := s.mux.opt.TestAfterAbortStop; code == CodeAborted && hook != nil {
		hook(&streamConn{s})
	}
	if !send {
		return nil
	}
	err := s.mux.emit("close", Frame{ID: s.id, Error: code})
	s.releaseSlot()
	return err
}

// handleFrame applies a notification to an existing stream. Only the channel reader calls it.
func (s *stream) handleFrame(f frame) error {
	s.flowMu.Lock()
	closed := s.peerClosed
	s.flowMu.Unlock()
	if closed {
		return nil
	}
	switch f.typ {
	case frameOpenResult:
		fr, err := decodeJSON(f)
		if err != nil {
			return err
		}
		return s.handleOpenResult(fr)
	case frameData:
		return s.handleData(f.payload)
	case frameWindow:
		return s.handleWindow(int(binary.BigEndian.Uint32(f.payload)))
	case frameHalfClose:
		return s.handleHalfClose()
	case frameClose:
		fr, err := decodeJSON(f)
		if err != nil {
			return err
		}
		s.handleClose(fr)
		return nil
	}
	return errors.New("unknown channel frame")
}

// handleOpenResult completes a Dial waiting for the peer's answer.
func (s *stream) handleOpenResult(f Frame) error {
	if s.established {
		return errors.New("unexpected result")
	}
	s.established = f.Error == ""
	var err error
	if f.Error != "" {
		err = &Error{Code: f.Error, peer: true}
	} else {
		s.openReason = f.Reason
	}
	select {
	case s.opened <- err:
		return nil
	default:
		return errors.New("duplicate result")
	}
}

// handleData stores received bytes in the ring buffer within the receive credit.
func (s *stream) handleData(b []byte) error {
	if !s.established {
		return errors.New("data before open result")
	}
	s.flowMu.Lock()
	if s.receivedEOF || len(b) > s.recvCredit {
		s.flowMu.Unlock()
		return errors.New("receive credit exceeded")
	}
	s.recvCredit -= len(b)
	first := min(len(b), windowSize-s.recvTail)
	copy(s.recvBuffer[s.recvTail:], b[:first])
	copy(s.recvBuffer, b[first:])
	s.recvTail = (s.recvTail + len(b)) % windowSize
	s.buffered += len(b)
	s.flowMu.Unlock()
	s.wake()
	return nil
}

// handleWindow returns send credit granted by the peer.
func (s *stream) handleWindow(n int) error {
	s.flowMu.Lock()
	if n <= 0 || n > windowSize || s.sendCredit+n > windowSize {
		s.flowMu.Unlock()
		return errors.New("invalid window")
	}
	s.sendCredit += n
	s.flowMu.Unlock()
	select {
	case s.credit <- 1:
	default:
	}
	return nil
}

// handleHalfClose marks the end of the peer's data.
func (s *stream) handleHalfClose() error {
	s.flowMu.Lock()
	if s.receivedEOF {
		s.flowMu.Unlock()
		return errors.New("duplicate eof")
	}
	s.receivedEOF = true
	s.flowMu.Unlock()
	s.wake()
	return nil
}

// handleClose ends the stream from the peer's side: pending and later writes fail at once, reads
// return the data received before and then EOF (ErrAborted when the close carries an error), and the
// stream's slot is freed once that data has been read (see release).
func (s *stream) handleClose(f Frame) {
	// Drain incoming bytes before EOF. Closing the application's read side here would make
	// HTTP transports abort their reader before buffered responses are consumed.
	s.flowMu.Lock()
	s.peerClosed = true
	s.aborted = f.Error != ""
	s.networkCancel()
	s.flowMu.Unlock()
	// Nothing more can be sent: stop transmit and fail the application's writes. This comes before
	// the end of the received data, so that an application that reads EOF cannot write any more.
	close(s.peerGone)
	s.pipeR.Close()
	s.flowMu.Lock()
	s.receivedEOF = true
	drained := s.drained // after a half_close, receive may have finished already
	empty := s.buffered == 0
	s.flowMu.Unlock()
	if drained {
		s.release()
	} else if empty {
		// No received bytes remain buffered; free the slot synchronously before the reader handles
		// a subsequent open from the peer, while letting receive deliver EOF.
		s.releaseSlot()
	}
	s.wake()
	select {
	case s.opened <- io.ErrClosedPipe:
	default:
	}
}
