package clientproxy

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type countListener struct {
	net.Listener
	n *atomic.Int32
}

func (l *countListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err == nil {
		l.n.Add(1)
	}
	return c, err
}

// countingServer is an HTTP server on 127.0.0.1 that counts accepted TCP connections.
func countingServer(t *testing.T, h http.Handler) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	n := &atomic.Int32{}
	srv := httptest.NewUnstartedServer(h)
	srv.Listener = &countListener{Listener: ln, n: n}
	srv.Start()
	t.Cleanup(srv.Close)
	return srv, n
}

func okHandler(body string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, body)
	})
}

func proxyGet(t *testing.T, client *http.Client, raw string, want int) {
	t.Helper()
	resp, err := client.Get(raw)
	if err != nil {
		t.Fatalf("GET %s: %v", raw, err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != want {
		t.Fatalf("GET %s: status %d, want %d", raw, resp.StatusCode, want)
	}
}

func proxyEvents(t *testing.T, g *Gateway) []Event {
	t.Helper()
	st, err := g.Status(StatusInput{MaxEvents: 100})
	if err != nil {
		t.Fatal(err)
	}
	return st.Events
}

func countResult(events []Event, result string) int {
	n := 0
	for _, e := range events {
		if e.Result == result {
			n++
		}
	}
	return n
}

func TestPlainHTTPReusesStreamAndDestination(t *testing.T) {
	srv, accepts := countingServer(t, okHandler("ok"))
	target, g, _, _ := pair(t, []string{"127.0.0.1:*"})
	client := proxyClient(t, target)
	for range 4 {
		proxyGet(t, client, srv.URL, 200)
	}
	if got := accepts.Load(); got != 1 {
		t.Fatalf("destination accepts %d, want 1", got)
	}
	events := proxyEvents(t, g)
	if countResult(events, channel.Allowed) != 1 {
		t.Fatalf("allowed events %+v", events)
	}
	st, err := g.Status(StatusInput{})
	if err != nil || len(st.Connections) != 1 {
		t.Fatalf("connections %+v %v", st.Connections, err)
	}
}

func TestDestinationChangeOpensNewStream(t *testing.T) {
	a, _ := countingServer(t, okHandler("a"))
	b, _ := countingServer(t, okHandler("b"))
	target, g, _, _ := pair(t, []string{"127.0.0.1:*"})
	client := proxyClient(t, target)
	proxyGet(t, client, a.URL, 200)
	proxyGet(t, client, a.URL, 200)
	st, err := g.Status(StatusInput{})
	if err != nil || len(st.Connections) != 1 {
		t.Fatalf("before change %+v %v", st.Connections, err)
	}
	first := st.Connections[0].ConnectionID
	proxyGet(t, client, b.URL, 200)
	bPort := b.Listener.Addr().(*net.TCPAddr).Port
	var open channel.OpenConnection
	testutil.WaitFor(t, 2*time.Second, "old stream still open", func() bool {
		st, err = g.Status(StatusInput{})
		if err != nil || len(st.Connections) != 1 {
			return false
		}
		open = st.Connections[0]
		return open.Port == bPort && open.ConnectionID != first
	})
	closed := false
	for _, e := range proxyEvents(t, g) {
		if e.Result == channel.Closed && e.ConnectionID == first {
			closed = true
		}
	}
	if !closed || countResult(proxyEvents(t, g), channel.Allowed) != 2 {
		t.Fatalf("events %+v", proxyEvents(t, g))
	}
}

func TestClientConnectionsUseSeparateStreams(t *testing.T) {
	srv, accepts := countingServer(t, okHandler("ok"))
	target, g, _, _ := pair(t, []string{"127.0.0.1:*"})
	proxyGet(t, proxyClient(t, target), srv.URL, 200)
	proxyGet(t, proxyClient(t, target), srv.URL, 200)
	if got := accepts.Load(); got != 2 {
		t.Fatalf("destination accepts %d, want 2", got)
	}
	st, err := g.Status(StatusInput{})
	if err != nil || len(st.Connections) != 2 {
		t.Fatalf("connections %+v %v", st.Connections, err)
	}
	if countResult(proxyEvents(t, g), channel.Allowed) != 2 {
		t.Fatalf("events %+v", proxyEvents(t, g))
	}
}

func TestRulesUpdateClosesIdlePlainStream(t *testing.T) {
	srv := httptest.NewServer(okHandler("ok"))
	defer srv.Close()
	target, g, _, _ := pair(t, []string{"127.0.0.1:*"})
	client := proxyClient(t, target)
	proxyGet(t, client, srv.URL, 200)
	testutil.WaitFor(t, 2*time.Second, "stream not waiting for the next request", func() bool {
		return g.idlePlainCount() == 1
	})
	st, err := g.Status(StatusInput{})
	if err != nil || len(st.Connections) != 1 {
		t.Fatalf("connections %+v %v", st.Connections, err)
	}
	if _, err = g.UpdateRules(UpdateRulesInput{ExpectedRevision: st.Revision, AllowHosts: []string{}, DenyHosts: []string{"127.0.0.1:*"}}); err != nil {
		t.Fatal(err)
	}
	testutil.WaitFor(t, 2*time.Second, "idle stream still open", func() bool {
		st, _ = g.Status(StatusInput{})
		return len(st.Connections) == 0 && g.idlePlainCount() == 0
	})
	proxyGet(t, client, srv.URL, http.StatusForbidden)
	if countResult(proxyEvents(t, g), channel.Denied) < 1 {
		t.Fatalf("events %+v", proxyEvents(t, g))
	}
}

func TestReusedRequestCheckedWhileStreamBusy(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		once.Do(func() { close(entered) })
		<-release
		io.WriteString(w, "ok")
	}))
	defer srv.Close()
	target, g, _, _ := pair(t, []string{"127.0.0.1:*"})
	client := proxyClient(t, target)
	type result struct {
		code int
		err  error
	}
	done := make(chan result, 1)
	go func() {
		resp, err := client.Get(srv.URL)
		if err != nil {
			done <- result{err: err}
			return
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		done <- result{code: resp.StatusCode}
	}()
	select {
	case <-entered:
	case <-time.After(5 * time.Second):
		t.Fatal("destination handler was not entered")
	}
	if g.idlePlainCount() != 0 {
		t.Fatal("in-progress stream is marked idle")
	}
	st, err := g.Status(StatusInput{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = g.UpdateRules(UpdateRulesInput{ExpectedRevision: st.Revision, DenyHosts: []string{"127.0.0.1:*"}}); err != nil {
		t.Fatal(err)
	}
	if g.idlePlainCount() != 0 {
		t.Fatal("rules update touched the in-progress stream")
	}
	close(release)
	res := <-done
	if res.err != nil || res.code != 200 {
		t.Fatalf("first request %+v", res)
	}
	testutil.WaitFor(t, 2*time.Second, "stream not held after the response", func() bool {
		st, _ = g.Status(StatusInput{})
		return len(st.Connections) == 1
	})
	id := st.Connections[0].ConnectionID
	proxyGet(t, client, srv.URL, http.StatusForbidden)
	var deniedID uint64
	var deniedReason string
	found := false
	for _, e := range proxyEvents(t, g) {
		if e.Result == channel.Denied {
			found = true
			deniedID = e.ConnectionID
			deniedReason = e.Reason
		}
	}
	if !found || deniedID == 0 || deniedID == id || deniedReason != channel.ReasonNotAllowed {
		t.Fatalf("denied id %d reason %q stream %d events %+v", deniedID, deniedReason, id, proxyEvents(t, g))
	}
	testutil.WaitFor(t, 2*time.Second, "denied stream still open", func() bool {
		st, _ = g.Status(StatusInput{})
		return len(st.Connections) == 0
	})
}

func TestConnectionCloseDropsHeldStream(t *testing.T) {
	t.Run("request", func(t *testing.T) {
		srv, _ := countingServer(t, okHandler("ok"))
		target, g, _, _ := pair(t, []string{"127.0.0.1:*"})
		client := proxyClient(t, target)
		req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Close = true
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("status %d", resp.StatusCode)
		}
		testutil.WaitFor(t, 2*time.Second, "stream still open after Connection: close", func() bool {
			st, _ := g.Status(StatusInput{})
			return len(st.Connections) == 0
		})
		if countResult(proxyEvents(t, g), channel.Allowed) != 1 {
			t.Fatalf("events %+v", proxyEvents(t, g))
		}
		proxyGet(t, client, srv.URL, 200)
		if countResult(proxyEvents(t, g), channel.Allowed) != 2 {
			t.Fatalf("events %+v", proxyEvents(t, g))
		}
	})
	t.Run("response", func(t *testing.T) {
		srv, accepts := countingServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Connection", "close")
			io.WriteString(w, "ok")
		}))
		target, g, _, _ := pair(t, []string{"127.0.0.1:*"})
		client := proxyClient(t, target)
		proxyGet(t, client, srv.URL, 200)
		testutil.WaitFor(t, 2*time.Second, "stream still open after the response closed it", func() bool {
			st, _ := g.Status(StatusInput{})
			return len(st.Connections) == 0
		})
		proxyGet(t, client, srv.URL, 200)
		if got := accepts.Load(); got != 2 {
			t.Fatalf("destination accepts %d, want 2", got)
		}
		if countResult(proxyEvents(t, g), channel.Allowed) != 2 {
			t.Fatalf("events %+v", proxyEvents(t, g))
		}
	})
}

func TestAuditStreamReused(t *testing.T) {
	plain := httptest.NewServer(okHandler("ok"))
	defer plain.Close()
	secure := httptest.NewTLSServer(okHandler("ok"))
	defer secure.Close()
	target, _, _, _ := pair(t, []string{"127.0.0.1:*"})
	log := filepath.Join(t.TempDir(), "audit.log")
	al, err := audit.Open(log)
	if err != nil {
		t.Fatal(err)
	}
	al.SetMask(target.Mask)
	target.SetAudit(al)
	client := proxyClient(t, target)
	proxyGet(t, client, plain.URL, 200)
	proxyGet(t, client, plain.URL, 200)
	resp, err := client.Get(secure.URL)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("CONNECT status %d", resp.StatusCode)
	}
	var httpReuse []bool
	var sawConnect bool
	for _, rec := range auditRecords(t, log, "proxy_connect") {
		switch rec["kind"] {
		case channel.KindHTTP:
			v, ok := rec["stream_reused"].(bool)
			if !ok {
				t.Fatalf("plain HTTP record missing stream_reused: %+v", rec)
			}
			httpReuse = append(httpReuse, v)
		case channel.KindConnect:
			sawConnect = true
			if _, ok := rec["stream_reused"]; ok {
				t.Fatalf("CONNECT recorded stream_reused: %+v", rec)
			}
		}
	}
	if !sawConnect || len(httpReuse) != 2 || httpReuse[0] || !httpReuse[1] {
		t.Fatalf("reuse %v connect %v", httpReuse, sawConnect)
	}
}

func TestKeepAliveWindowClosesHeldStream(t *testing.T) {
	// 300ms is kept on the bridge. The hello floors the target to 1s, so the bridge's
	// header wait is what closes the held stream, and the client connection outlives it.
	srv, accepts := countingServer(t, okHandler("ok"))
	target, g, _, _ := pairOpt(t, GatewayOptions{Allow: []string{"127.0.0.1:*"}, IdleTimeout: 300 * time.Millisecond})
	if g.idle != 300*time.Millisecond || target.idle != time.Second {
		t.Fatalf("bridge %v target %v", g.idle, target.idle)
	}
	client := proxyClient(t, target)
	proxyGet(t, client, srv.URL, 200)
	proxyGet(t, client, srv.URL, 200)
	if got := accepts.Load(); got != 1 {
		t.Fatalf("destination accepts %d, want 1", got)
	}
	if countResult(proxyEvents(t, g), channel.Allowed) != 1 {
		t.Fatalf("events %+v", proxyEvents(t, g))
	}
	start := time.Now()
	var closed Event
	testutil.WaitFor(t, 2*time.Second, "held stream was not closed", func() bool {
		for _, e := range proxyEvents(t, g) {
			if e.Result == channel.Closed {
				closed = e
				return true
			}
		}
		return false
	})
	if closed.Reason != channel.ReasonIdle || time.Since(start) > 900*time.Millisecond {
		t.Fatalf("closed %+v after %v", closed, time.Since(start))
	}
	proxyGet(t, client, srv.URL, 200)
	if got := accepts.Load(); got != 2 {
		t.Fatalf("destination accepts %d after the window, want 2", got)
	}
	if countResult(proxyEvents(t, g), channel.Allowed) != 2 {
		t.Fatalf("events %+v", proxyEvents(t, g))
	}
}

// breakConn fails one write with nothing sent, so a reused bodyless request can be retried.
type breakConn struct {
	net.Conn
	breakNext *atomic.Bool
}

func (b *breakConn) Write(p []byte) (int, error) {
	if b.breakNext.CompareAndSwap(true, false) {
		return 0, io.ErrClosedPipe
	}
	return b.Conn.Write(p)
}

func TestBodylessRetryAfterHeldStreamWriteFails(t *testing.T) {
	srv, accepts := countingServer(t, okHandler("ok"))
	target, g, _, _ := pair(t, []string{"127.0.0.1:*"})
	var breakNext atomic.Bool
	var wrapped atomic.Bool
	target.streamWrap = func(c net.Conn) net.Conn {
		if wrapped.CompareAndSwap(false, true) {
			return &breakConn{Conn: c, breakNext: &breakNext}
		}
		return c
	}
	client := proxyClient(t, target)
	proxyGet(t, client, srv.URL, 200)
	if accepts.Load() != 1 || countResult(proxyEvents(t, g), channel.Allowed) != 1 {
		t.Fatalf("accepts %d events %+v", accepts.Load(), proxyEvents(t, g))
	}
	breakNext.Store(true)
	proxyGet(t, client, srv.URL, 200)
	if got := accepts.Load(); got != 2 {
		t.Fatalf("destination accepts %d, want 2", got)
	}
	if countResult(proxyEvents(t, g), channel.Allowed) != 2 {
		t.Fatalf("events %+v", proxyEvents(t, g))
	}
}

func TestRequestWithBodyNotRetriedWhenHeldWriteFails(t *testing.T) {
	srv, accepts := countingServer(t, okHandler("ok"))
	target, g, _, _ := pair(t, []string{"127.0.0.1:*"})
	var breakNext atomic.Bool
	var wrapped atomic.Bool
	target.streamWrap = func(c net.Conn) net.Conn {
		if wrapped.CompareAndSwap(false, true) {
			return &breakConn{Conn: c, breakNext: &breakNext}
		}
		return c
	}
	client := proxyClient(t, target)
	proxyGet(t, client, srv.URL, 200)
	breakNext.Store(true)
	req, err := http.NewRequest(http.MethodPost, srv.URL, strings.NewReader("body"))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("status %d, want 502", resp.StatusCode)
	}
	if got := accepts.Load(); got != 1 {
		t.Fatalf("destination accepts %d, want 1", got)
	}
	if countResult(proxyEvents(t, g), channel.Allowed) != 1 {
		t.Fatalf("events %+v", proxyEvents(t, g))
	}
}

func TestCONNECTClosesHeldPlainStream(t *testing.T) {
	plain := httptest.NewServer(okHandler("ok"))
	defer plain.Close()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				io.Copy(c, c)
			}()
		}
	}()
	target, g, _, _ := pair(t, []string{"127.0.0.1:*"})
	u, err := url.Parse(target.URL)
	if err != nil {
		t.Fatal(err)
	}
	c, err := net.Dial("tcp", u.Host)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	br := bufio.NewReader(c)
	plainURL, _ := url.Parse(plain.URL)
	req := "GET " + plain.URL + "/ HTTP/1.1\r\nHost: " + plainURL.Host + "\r\nProxy-Authorization: " + target.auth + "\r\n\r\n"
	for range 2 {
		if _, err = io.WriteString(c, req); err != nil {
			t.Fatal(err)
		}
		resp, err := http.ReadResponse(br, nil)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode != 200 {
			t.Fatalf("status %d", resp.StatusCode)
		}
	}
	st, err := g.Status(StatusInput{})
	if err != nil || len(st.Connections) != 1 {
		t.Fatalf("plain connections %+v %v", st.Connections, err)
	}
	plainID := st.Connections[0].ConnectionID
	addr := ln.Addr().String()
	if _, err = io.WriteString(c, "CONNECT "+addr+" HTTP/1.1\r\nHost: "+addr+"\r\nProxy-Authorization: "+target.auth+"\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("CONNECT %s", resp.Status)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	testutil.WaitFor(t, 2*time.Second, "plain stream still open beside CONNECT", func() bool {
		st, _ = g.Status(StatusInput{})
		return len(st.Connections) == 1 && st.Connections[0].ConnectionID != plainID && st.Connections[0].Port == port
	})
	closed := false
	for _, e := range proxyEvents(t, g) {
		if e.Result == channel.Closed && e.ConnectionID == plainID {
			closed = true
		}
	}
	if !closed {
		t.Fatalf("plain stream %d was not closed: %+v", plainID, proxyEvents(t, g))
	}
	if _, err = c.Write([]byte("xyz")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 3)
	if _, err = io.ReadFull(br, buf); err != nil || string(buf) != "xyz" {
		t.Fatalf("%q %v", buf, err)
	}
}

// idlePlainCount is the number of plain HTTP streams waiting for a request header.
func (g *Gateway) idlePlainCount() int {
	g.idleMu.Lock()
	defer g.idleMu.Unlock()
	return len(g.idlePlain)
}
