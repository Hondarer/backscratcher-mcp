package channel

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type refusedByRules struct{}

func (refusedByRules) Error() string    { return "policy: connection not allowed" }
func (refusedByRules) NotAllowed() bool { return true }

// DialCode tells a refusal by the destination rules, a timeout, a failed name resolution and a
// refused connection apart; anything else is a plain failure.
func TestDialCode(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want string
	}{
		{&net.OpError{Op: "dial", Err: refusedByRules{}}, CodeNotAllowed},
		{fmt.Errorf("dial: %w", context.DeadlineExceeded), CodeTimeout},
		{&net.OpError{Op: "dial", Err: os.ErrDeadlineExceeded}, CodeTimeout},
		{&net.OpError{Op: "dial", Err: &net.DNSError{Err: "no such host", Name: "x.invalid", IsNotFound: true}}, CodeNoName},
		{&net.OpError{Op: "dial", Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)}, CodeRefused},
		{errors.New("internet proxy rejected CONNECT"), CodeFailed},
	} {
		if got := DialCode(tt.err); got != tt.want {
			t.Errorf("%v: %s, want %s", tt.err, got, tt.want)
		}
	}
	if r, reason := Describe(CodeNoName); r != Failed || reason != "name not resolved" {
		t.Errorf("Describe(%s) = %s %s", CodeNoName, r, reason)
	}
}

// Only an answer of the peer to Dial is decided there; the own limit and other errors are decided here.
func TestFromPeer(t *testing.T) {
	if !FromPeer(fmt.Errorf("open: %w", &Error{Code: CodeRefused, peer: true})) {
		t.Error("peer answer not from peer")
	}
	for _, err := range []error{ErrLimit, &Error{Code: CodeClosed}, context.DeadlineExceeded, nil} {
		if FromPeer(err) {
			t.Errorf("%v from peer", err)
		}
	}
}

// The features registered on one Options number their attempts from one counter, and an allowed
// event has no side.
func TestConnectionIDsAndEvents(t *testing.T) {
	var o Options
	a, b := o.ConnectionIDs(), o.ConnectionIDs()
	if a != b || a.Next() != 1 || b.Next() != 2 {
		t.Fatal("connection IDs not shared")
	}
	if e := NewConnEvent(1, 7, SideBridge, "h", 1, Allowed, ReasonEstablished); e.Side != "" || e.ConnectionID != 7 {
		t.Errorf("allowed event %+v", e)
	}
	if e := NewConnEvent(2, 8, SideTarget, "h", 1, Denied, ReasonNotAllowed); e.Side != SideTarget {
		t.Errorf("denied event %+v", e)
	}
}

// A limiter serves MaxStreams connections at once, records each refusal and answers a refused
// connection before closing it; closing an accepted connection frees its place.
func TestLimiter(t *testing.T) {
	var refused atomic.Int32
	l := NewLimiter(func() { refused.Add(1) })
	var releases []func()
	for range MaxStreams {
		release, ok := l.Acquire()
		if !ok {
			t.Fatal("refused below the limit")
		}
		releases = append(releases, release)
	}
	if _, ok := l.Acquire(); ok || refused.Load() != 1 {
		t.Fatalf("limit not enforced: refused %d", refused.Load())
	}
	releases[0]()
	releases[0]() // a second release does not free another place
	if _, ok := l.Acquire(); !ok {
		t.Fatal("released place not reused")
	}
	if _, ok := l.Acquire(); ok {
		t.Fatal("double release freed two places")
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	refused.Store(0)
	l = NewLimiter(func() { refused.Add(1) })
	for range MaxStreams - 1 {
		l.Acquire()
	}
	limited := l.Listen(ln, func(c net.Conn) { c.Write([]byte("busy")) })
	accepted := make(chan net.Conn, 2)
	go func() {
		for {
			c, err := limited.Accept()
			if err != nil {
				return
			}
			accepted <- c
		}
	}()
	first, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	held := <-accepted
	second, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	second.SetReadDeadline(time.Now().Add(5 * time.Second))
	b := make([]byte, 8)
	if n, _ := second.Read(b); string(b[:n]) != "busy" {
		t.Fatalf("refused connection got %q", b[:n])
	}
	held.Close()
	third, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer third.Close()
	select {
	case c := <-accepted:
		c.Close()
	case <-time.After(5 * time.Second):
		t.Fatal("place of a closed connection not freed")
	}
	if refused.Load() != 1 {
		t.Fatalf("refusals recorded %d, want 1", refused.Load())
	}
}
