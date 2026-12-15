package clientproxy

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(b []byte) (int, error) {
	n, err := c.r.Read(b)
	c.n += int64(n)
	return n, err
}

// waitConnection waits until connections lists only one connection with the given bytes.
func waitConnection(t *testing.T, g *Gateway, to, from int64) channel.OpenConnection {
	t.Helper()
	var st Status
	testutil.WaitFor(t, 5*time.Second, "connection not listed", func() bool {
		st, _ = g.Status(StatusInput{})
		return len(st.Connections) == 1 && st.Connections[0].BytesToDestination == to && st.Connections[0].BytesFromDestination == from
	})
	return st.Connections[0]
}

func connectionEvents(t *testing.T, g *Gateway, after, id uint64) []Event {
	t.Helper()
	st, err := g.Status(StatusInput{AfterSeq: after, MaxEvents: 100})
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

// An established proxied connection (a CONNECT tunnel or an HTTP request stream) is listed in
// connections with the bytes relayed each way while it is open, and gets a closed event with the
// reason of its end, after which it is no longer listed and the active connections go back.
func TestConnectionsAndClosedEvents(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			c, err := listener.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				io.Copy(c, c)
				c.(*net.TCPConn).CloseWrite()
			}()
		}
	}()
	echoPort := listener.Addr().(*net.TCPAddr).Port
	// The web server sends the request body back, then rest more bytes once the channel received
	// from release is closed. The request sends Connection: close so the stream ends with the
	// response; a keep-alive stream would wait for another request.
	const rest = 1 << 20
	release := make(chan chan struct{}, 1)
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Length", strconv.Itoa(len(b)+rest))
		w.Write(b)
		w.(http.Flusher).Flush()
		select {
		case <-<-release:
		case <-r.Context().Done():
			return
		}
		w.Write(make([]byte, rest))
	}))
	defer web.Close()
	webPort := web.Listener.Addr().(*net.TCPAddr).Port

	_, g, remote, _ := pair(t, []string{"127.0.0.1:*"})
	// A short idle timeout for the idle timeout cases, long enough for the other cases' pauses.
	g.idle = time.Second
	data := bytes.Repeat([]byte("0123456789"), 10000)
	n := int64(len(data))

	for _, kind := range []string{channel.KindConnect, channel.KindHTTP} {
		for _, end := range []string{channel.ReasonClosedByPeer, channel.ReasonReset, channel.ReasonIdle} {
			t.Run(kind+"/"+end, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				port := echoPort
				if kind == channel.KindHTTP {
					port = webPort
				}
				c, err := remote.Dial(ctx, kind, "127.0.0.1", port, 0)
				if err != nil {
					t.Fatal(err)
				}
				defer c.Close()
				c.SetDeadline(time.Now().Add(10 * time.Second))
				to, from := n, n
				var body io.Reader
				var counted *countingReader
				releaseRest := func() {}
				if kind == channel.KindConnect {
					c.Write(data)
					if _, err := io.ReadFull(c, make([]byte, n)); err != nil {
						t.Fatal(err)
					}
				} else {
					next := make(chan struct{})
					release <- next
					releaseRest = sync.OnceFunc(func() { close(next) })
					defer releaseRest()
					req := "POST / HTTP/1.1\r\nHost: 127.0.0.1\r\nConnection: close\r\nContent-Length: " + strconv.Itoa(len(data)) + "\r\n\r\n" + string(data)
					c.Write([]byte(req))
					counted = &countingReader{r: c}
					resp, err := http.ReadResponse(bufio.NewReader(counted), nil)
					if err != nil {
						t.Fatal(err)
					}
					if _, err := io.ReadFull(resp.Body, make([]byte, n)); err != nil {
						t.Fatal(err)
					}
					body = resp.Body
					to, from = int64(len(req)), counted.n
				}
				open := waitConnection(t, g, to, from)
				if open.Host != "127.0.0.1" || open.Port != port || open.ConnectionID == 0 {
					t.Fatalf("connection %+v", open)
				}
				if _, err := time.Parse(time.RFC3339, open.Opened); err != nil {
					t.Fatalf("opened %q: %v", open.Opened, err)
				}
				time.Sleep(50 * time.Millisecond)
				if later := waitConnection(t, g, to, from); later.IdleMS < open.IdleMS+40 {
					t.Fatalf("idle_ms did not grow: %d then %d", open.IdleMS, later.IdleMS)
				}
				established := connectionEvents(t, g, 0, open.ConnectionID)
				if len(established) != 1 || established[0].Result != channel.Allowed {
					t.Fatalf("events before the end %+v", established)
				}

				switch {
				case end == channel.ReasonReset:
					c.(interface{ Abort() error }).Abort()
				case end == channel.ReasonClosedByPeer && kind == channel.KindConnect:
					c.(interface{ CloseWrite() error }).CloseWrite()
					io.ReadAll(c)
				case end == channel.ReasonClosedByPeer:
					// The response ends; the stream closes after it.
					releaseRest()
					if _, err := io.ReadAll(body); err != nil {
						t.Fatal(err)
					}
					from = counted.n
				case kind == channel.KindHTTP:
					// The rest of the response waits for this side, which reads nothing more.
					releaseRest()
				}
				var closed []Event
				testutil.WaitFor(t, 5*time.Second, "closed event missing", func() bool {
					closed = connectionEvents(t, g, established[0].Seq, open.ConnectionID)
					return len(closed) > 0
				})
				e := closed[0]
				bytesOK := *e.BytesToDestination == to && *e.BytesFromDestination == from
				if end == channel.ReasonIdle && kind == channel.KindHTTP {
					bytesOK = *e.BytesToDestination == to && *e.BytesFromDestination >= from
				}
				if len(closed) != 1 || e.Result != channel.Closed || e.Reason != end || e.Side != "" || e.Host != "127.0.0.1" || e.Port != port || !bytesOK || *e.DurationMS < 50 {
					t.Fatalf("closed events %+v (bytes %d %d, want %d %d)", closed, *e.BytesToDestination, *e.BytesFromDestination, to, from)
				}
				testutil.WaitFor(t, 5*time.Second, "connection still counted", func() bool {
					st, _ := g.Status(StatusInput{})
					return len(st.Connections) == 0 && st.ActiveConnections == 0
				})
			})
		}
	}

	t.Run("session ended", func(t *testing.T) {
		_, g, remote, bridge := pair(t, []string{"127.0.0.1:*"})
		c, err := remote.Dial(context.Background(), channel.KindConnect, "127.0.0.1", echoPort, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		c.Write(data)
		io.ReadFull(c, make([]byte, n))
		open := waitConnection(t, g, n, n)
		bridge.Close()
		testutil.WaitFor(t, 5*time.Second, "closed event missing", func() bool {
			for _, e := range connectionEvents(t, g, 0, open.ConnectionID) {
				if e.Result == channel.Closed {
					if e.Reason != channel.ReasonSessionEnded {
						t.Fatalf("closed event %+v", e)
					}
					return true
				}
			}
			return false
		})
	})
}
