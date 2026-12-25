package channel

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"reflect"
	"syscall"
	"testing"
	"time"
)

// forwardPair negotiates a bridge and a target whose forward streams run handle.
func forwardPair(t *testing.T, handle func(context.Context, *Incoming)) (*Conn, *Conn) {
	t.Helper()
	var targetOpt Options
	targetOpt.Features = []string{ForwardLocal}
	targetOpt.Handle(KindForward, handle)
	return pair(t, Options{Features: []string{ForwardLocal}}, targetOpt)
}

func dialForward(t *testing.T, bridge *Conn) net.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, err := bridge.Dial(ctx, KindForward, "localhost", 80, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func waitActive(t *testing.T, c *Conn, want int) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for c.Active() != want {
		if time.Now().After(deadline) {
			t.Fatalf("%d streams open, want %d", c.Active(), want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// A canceled context ends a relay normally: it is not a connection that was cut off.
func TestAbortiveErrors(t *testing.T) {
	for _, err := range []error{context.Canceled, net.ErrClosed, io.ErrClosedPipe, os.ErrDeadlineExceeded} {
		if abortive(&net.OpError{Op: "read", Err: err}) {
			t.Errorf("%v is taken as a connection cut off", err)
		}
	}
	if !abortive(&net.OpError{Op: "read", Err: syscall.ECONNRESET}) {
		t.Error("a reset is not taken as a connection cut off")
	}
}

// When the peer closes a stream, a write waiting for credit returns at once, and the stream's slot is
// freed even before the application closes its side.
func TestPeerCloseReleasesWriterAndSlot(t *testing.T) {
	writeErr := make(chan error, 1)
	release := make(chan struct{})
	defer close(release)
	bridge, target := forwardPair(t, func(ctx context.Context, in *Incoming) {
		c, err := in.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		chunk := make([]byte, 32<<10)
		for {
			if _, err := c.Write(chunk); err != nil {
				writeErr <- err
				break
			}
		}
		<-release // keep the application's side open
	})
	c := dialForward(t, bridge)
	time.Sleep(200 * time.Millisecond) // the target fills the window and waits for credit
	c.Close()
	select {
	case err := <-writeErr:
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("write error %v, want io.ErrClosedPipe", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the write waiting for credit did not return")
	}
	waitActive(t, target, 0)
}

// A peer that half-closes a stream and closes it later also frees the slot, although the application
// read the end of the data before the close arrived.
func TestCloseAfterHalfCloseReleasesSlot(t *testing.T) {
	eof := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	bridge, target := forwardPair(t, func(ctx context.Context, in *Incoming) {
		c, err := in.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		io.Copy(io.Discard, c)
		close(eof)
		<-release // keep the application's side open
	})
	c := dialForward(t, bridge)
	c.(*streamConn).CloseWrite()
	select {
	case <-eof:
	case <-time.After(5 * time.Second):
		t.Fatal("the target did not read the end of the data")
	}
	c.Close()
	waitActive(t, target, 0)
}

// A write that the stream has taken succeeds even when the peer answers and closes before the bytes
// are confirmed sent, as with a request-response exchange (remote DNS).
func TestWriteTakenBeforePeerCloseSucceeds(t *testing.T) {
	bridge, _ := forwardPair(t, func(ctx context.Context, in *Incoming) {
		c, err := in.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		b := make([]byte, 2)
		if _, err := io.ReadFull(c, b); err == nil {
			c.Write([]byte("answer"))
		}
	})
	for i := range 200 {
		c := dialForward(t, bridge)
		if _, err := c.Write([]byte("q\n")); err != nil {
			t.Fatalf("exchange %d: write: %v", i, err)
		}
		c.SetReadDeadline(time.Now().Add(10 * time.Second))
		if got, err := io.ReadAll(c); err != nil || string(got) != "answer" {
			t.Fatalf("exchange %d: read %q, %v", i, got, err)
		}
		c.Close()
	}
}

// A stream closed with Abort reaches the peer as ErrAborted after the data sent before; one closed
// with Close reaches it as EOF.
func TestAbortIsToldFromClose(t *testing.T) {
	for _, abort := range []bool{false, true} {
		bridge, _ := forwardPair(t, func(ctx context.Context, in *Incoming) {
			c, err := in.Accept()
			if err != nil {
				return
			}
			c.Write([]byte("partial"))
			if abort {
				c.(*streamConn).Abort()
			} else {
				c.Close()
			}
		})
		c := dialForward(t, bridge)
		c.SetReadDeadline(time.Now().Add(10 * time.Second))
		got, err := io.ReadAll(c)
		if string(got) != "partial" {
			t.Errorf("abort %v: read %q", abort, got)
		}
		if abort && !errors.Is(err, ErrAborted) {
			t.Errorf("aborted stream: read error %v, want ErrAborted", err)
		}
		if !abort && err != nil {
			t.Errorf("closed stream: read error %v, want EOF", err)
		}
		if _, err := c.Write([]byte("x")); err == nil {
			t.Errorf("abort %v: write to a stream the peer closed succeeded", abort)
		} else if abort && !errors.Is(err, ErrAborted) {
			t.Errorf("aborted stream: write error %v, want ErrAborted", err)
		}
	}
}

// relayTo answers forward streams by relaying them to the TCP listener l.
func relayTo(l net.Listener) func(context.Context, *Incoming) {
	return func(ctx context.Context, in *Incoming) {
		in.Answer(ctx, Answer{
			Timeout: 5 * time.Second,
			Dial: func(ctx context.Context) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "tcp", l.Addr().String())
			},
			Failed: func(error) string { return CodeFailed },
			Relay:  func(stream, external net.Conn) { Relay(stream, external, RelayOptions{}) },
		})
	}
}

func listen(t *testing.T) net.Listener {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l
}

type resetOnRead struct{ net.Conn }

func (resetOnRead) Read([]byte) (int, error) { return 0, syscall.ECONNRESET }

// Run the normal Close that the reverse copy can make as soon as Abort wakes it.
// Leave the channel writer stopped so we can inspect every queued close frame.
func TestRelayAbortWinsOverClose(t *testing.T) {
	opt := Options{TestAfterAbortStop: func(c io.Closer) { c.Close() }}
	conn := newConn(t.Context(), nil, nil, opt, false)
	defer conn.cancel()
	s, err := conn.newStream(1, KindForward, true)
	if err != nil {
		t.Fatal(err)
	}
	a, b := net.Pipe()
	defer b.Close()
	if reason := Relay(&streamConn{s}, resetOnRead{a}, RelayOptions{}); reason != ReasonReset {
		t.Fatalf("relay ended with %q, want %q", reason, ReasonReset)
	}
	want := newFrame("close", Frame{ID: s.id, Error: CodeAborted})
	if got, _ := conn.nextControl(); !reflect.DeepEqual(got, want) {
		t.Fatalf("close frame %+v, want %+v", got, want)
	}
	if extra, ok := conn.nextControl(); ok {
		t.Fatalf("unexpected second frame %+v", extra)
	}
}

// A TCP reset on the target side reaches the bridge as ErrAborted, after the data sent before.
func TestRelayPassesResetToStream(t *testing.T) {
	l := listen(t)
	gotPartial := make(chan struct{})
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		_, _ = c.Write([]byte("partial"))
		select {
		case <-gotPartial:
		case <-t.Context().Done():
		}
		c.(*net.TCPConn).SetLinger(0)
		c.Close()
	}()
	bridge, _ := forwardPair(t, relayTo(l))
	c := dialForward(t, bridge)
	c.SetReadDeadline(time.Now().Add(10 * time.Second))
	head := make([]byte, len("partial"))
	if _, err := io.ReadFull(c, head); err != nil || string(head) != "partial" {
		t.Fatalf("read %q, %v; want %q", head, err, "partial")
	}
	close(gotPartial)
	rest, err := io.ReadAll(c)
	if len(rest) != 0 || !errors.Is(err, ErrAborted) {
		t.Fatalf("after reset: %q, %v; want ErrAborted", rest, err)
	}
}

// An aborted stream resets the TCP connection on the other end of the relay, while a closed one ends
// it normally (EOF).
func TestRelayPassesAbortToTCP(t *testing.T) {
	for _, abort := range []bool{true, false} {
		l := listen(t)
		readErr := make(chan error, 1)
		go func() {
			c, err := l.Accept()
			if err != nil {
				return
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(10 * time.Second))
			// Only read: a reset is reported to the next read (on Linux, a failed write would take it).
			_, err = c.Read(make([]byte, 1))
			readErr <- err
		}()
		bridge, target := forwardPair(t, relayTo(l))
		c := dialForward(t, bridge)
		waitActive(t, target, 1)
		if abort {
			c.(*streamConn).Abort()
		} else {
			c.Close()
		}
		select {
		case err := <-readErr:
			reset := err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, os.ErrDeadlineExceeded)
			if reset != abort {
				t.Errorf("abort %v: the server read %v", abort, err)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("abort %v: the relay kept the server connection", abort)
		}
		waitActive(t, target, 0)
	}
}

// A stream closed while the server is still sending stops the relay and frees the slot.
func TestRelayStopsWhenStreamCloses(t *testing.T) {
	l := listen(t)
	writeErr := make(chan error, 1)
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(10 * time.Second))
		chunk := bytes.Repeat([]byte("x"), 32<<10)
		for {
			if _, err := c.Write(chunk); err != nil {
				writeErr <- err
				return
			}
		}
	}()
	bridge, target := forwardPair(t, relayTo(l))
	c := dialForward(t, bridge)
	io.ReadFull(c, make([]byte, 64<<10))
	c.Close()
	select {
	case err := <-writeErr:
		if errors.Is(err, os.ErrDeadlineExceeded) {
			t.Errorf("the server's writes blocked until the deadline: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the relay kept the server connection after the close")
	}
	waitActive(t, target, 0)
}
