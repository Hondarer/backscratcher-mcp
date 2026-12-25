package forward

import (
	"bytes"
	"context"
	"io"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// connectThrough opens a connection through forward f to the echo server on port.
func connectThrough(t *testing.T, f Info, port int) net.Conn {
	t.Helper()
	if f.Direction != SOCKS {
		c := dial(t, "127.0.0.1", f.ListenPort)
		c.SetDeadline(time.Now().Add(10 * time.Second))
		return c
	}
	c, code := socksConnect(t, f.ListenPort, 1, []byte{127, 0, 0, 1}, port, 1)
	if code != socksSucceeded {
		t.Fatalf("SOCKS reply %d", code)
	}
	return c
}

// waitConnection waits until connections lists only one connection, with want bytes each way.
func (s *session) waitConnection(t *testing.T, want int64) Connection {
	t.Helper()
	var st Status
	testutil.WaitFor(t, 5*time.Second, "connection not listed", func() bool {
		st, _ = s.manager.Status(StatusInput{})
		return len(st.Connections) == 1 && st.Connections[0].BytesToDestination == want && st.Connections[0].BytesFromDestination == want
	})
	return st.Connections[0]
}

// events returns the events of connection id after seq.
func (s *session) events(t *testing.T, after, id uint64) []Event {
	t.Helper()
	st, err := s.manager.Status(StatusInput{AfterSeq: after, MaxEvents: 100})
	if err != nil {
		t.Fatal(err)
	}
	var out []Event
	for _, e := range st.Events {
		if e.ConnectionID == id {
			out = append(out, e)
		}
	}
	return out
}

// A normal Close during the target's Abort must preserve the reset in the bridge's event.
func TestRemoteResetDuringClose(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	s := start(t, sessionOptions{
		specs:          []Spec{{Remote, "127.0.0.1", 0, "127.0.0.1", port}},
		remote:         true,
		afterAbortStop: func(c io.Closer) { c.Close() },
	})
	c := connectThrough(t, s.forward(t, 1), port)
	defer c.Close()
	open := s.waitConnection(t, 0)
	if err := c.(*net.TCPConn).SetLinger(0); err != nil {
		t.Fatal(err)
	}
	c.Close()
	var events []Event
	testutil.WaitFor(t, 5*time.Second, "closed event missing", func() bool {
		events = s.events(t, 0, open.ConnectionID)
		return len(events) >= 2
	})
	if len(events) != 2 || events[1].Result != channel.Closed || events[1].Reason != channel.ReasonReset {
		t.Fatalf("events %+v, want a closed event with reason %q", events, channel.ReasonReset)
	}
}

// An established forwarded connection is listed in connections with the bytes relayed each way
// while it is open, and gets a closed event with the reason of its end, after which it is no longer
// listed and the active connection count returns to zero.
func TestConnectionsAndClosedEvents(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	s := start(t, sessionOptions{allowLocal: []string{"127.0.0.1:*"}, allowRemote: []string{"127.0.0.1:" + strconv.Itoa(port)}, local: true, remote: true})
	data := bytes.Repeat([]byte("0123456789"), 10000)
	n := int64(len(data))
	for _, direction := range []string{Local, Remote, SOCKS} {
		for _, end := range []string{channel.ReasonClosedByPeer, channel.ReasonReset, channel.ReasonForwardClosed} {
			t.Run(direction+"/"+end, func(t *testing.T) {
				in := OpenInput{Direction: direction, Host: "127.0.0.1", Port: port}
				if direction == SOCKS {
					in.Host, in.Port = "", 0
				}
				f, err := s.manager.Open(context.Background(), in)
				if err != nil {
					t.Fatal(err)
				}
				defer s.manager.CloseForward(f.ForwardID)
				c := connectThrough(t, f, port)
				defer c.Close()
				if _, err = c.Write(data); err != nil {
					t.Fatal(err)
				}
				if _, err = io.ReadFull(c, make([]byte, n)); err != nil {
					t.Fatal(err)
				}
				open := s.waitConnection(t, n)
				if open.ForwardID != f.ForwardID || open.Direction != direction || open.Host != "127.0.0.1" || open.Port != port || open.ConnectionID == 0 {
					t.Fatalf("connection %+v of forward %+v", open, f)
				}
				if _, err := time.Parse(time.RFC3339, open.Opened); err != nil {
					t.Fatalf("opened %q: %v", open.Opened, err)
				}
				time.Sleep(50 * time.Millisecond)
				if later := s.waitConnection(t, n); later.IdleMS < open.IdleMS+40 {
					t.Fatalf("idle_ms did not grow: %d then %d", open.IdleMS, later.IdleMS)
				}
				established := s.events(t, 0, open.ConnectionID)
				if len(established) != 1 || established[0].Result != channel.Allowed {
					t.Fatalf("events before the end %+v", established)
				}

				switch end {
				case channel.ReasonClosedByPeer:
					c.(*net.TCPConn).CloseWrite()
					if _, err := io.ReadAll(c); err != nil {
						t.Fatal(err)
					}
					c.Close()
				case channel.ReasonReset:
					c.(*net.TCPConn).SetLinger(0)
					c.Close()
				case channel.ReasonForwardClosed:
					if err := s.manager.CloseForward(f.ForwardID); err != nil {
						t.Fatal(err)
					}
				}
				var closed []Event
				testutil.WaitFor(t, 5*time.Second, "closed event missing", func() bool {
					closed = s.events(t, established[0].Seq, open.ConnectionID)
					return len(closed) > 0
				})
				e := closed[0]
				if len(closed) != 1 || e.Result != channel.Closed || e.Reason != end || e.Side != "" || e.ForwardID != f.ForwardID || e.Direction != direction || e.Host != "127.0.0.1" || e.Port != port ||
					*e.BytesToDestination != n || *e.BytesFromDestination != n || *e.DurationMS < 50 {
					t.Fatalf("closed events %+v", closed)
				}
				testutil.WaitFor(t, 5*time.Second, "connection still counted", func() bool {
					st, _ := s.manager.Status(StatusInput{})
					active := 0
					for _, i := range st.Forwards {
						active += i.ActiveConnections
					}
					return len(st.Connections) == 0 && active == 0 && st.ActiveConnections == 0
				})
			})
		}
	}

	t.Run("session ended", func(t *testing.T) {
		s := start(t, sessionOptions{specs: []Spec{{Local, "127.0.0.1", 0, "127.0.0.1", port}}, local: true})
		c := connectThrough(t, s.forward(t, 1), port)
		defer c.Close()
		c.Write(data)
		io.ReadFull(c, make([]byte, n))
		open := s.waitConnection(t, n)
		s.bridge.Close()
		testutil.WaitFor(t, 5*time.Second, "closed event missing", func() bool {
			for _, e := range s.events(t, 0, open.ConnectionID) {
				if e.Result == channel.Closed {
					if e.Reason != channel.ReasonSessionEnded {
						t.Fatalf("closed event %+v", e)
					}
					return true
				}
			}
			return false
		})
		if st, _ := s.manager.Status(StatusInput{}); len(st.Connections) != 0 {
			t.Fatalf("connections %+v", st.Connections)
		}
	})
}
