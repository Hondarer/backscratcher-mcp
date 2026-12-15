package clientproxy

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// negotiateProxy completes a hello with the HTTP proxy enabled and no gateway
// handler. set runs on the bridge options before the hello, so it can call
// SetProxyIdle. The target's idle fields come only from that hello.
func negotiateProxy(t *testing.T, set func(*channel.Options)) (*Target, *channel.Conn, *channel.Conn) {
	t.Helper()
	target, err := NewTarget()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(target.Close)
	a, b := channel.NewPipeTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	var targetOpt, bridgeOpt channel.Options
	target.Register(&targetOpt)
	bridgeOpt.Enable(channel.HTTPProxy)
	if set != nil {
		set(&bridgeOpt)
	}
	type connected struct {
		c   *channel.Conn
		err error
	}
	done := make(chan connected, 1)
	go func() {
		c, err := channel.Target(a, targetOpt).Connect(ctx)
		conn, _ := c.(*channel.Conn)
		done <- connected{conn, err}
	}()
	bridge, err := channel.Client(b, bridgeOpt).Connect(ctx)
	remote := <-done
	if err != nil || remote.err != nil {
		t.Fatalf("negotiation: bridge %v, target %v", err, remote.err)
	}
	t.Cleanup(func() { remote.c.Close(); bridge.Close() })
	return target, remote.c, bridge.(*channel.Conn)
}

func TestProxyIdleFromHello(t *testing.T) {
	t.Run("absent", func(t *testing.T) {
		target, remote, bridge := negotiateProxy(t, nil)
		if d, ok := remote.PeerProxyIdle(); ok {
			t.Fatalf("absent field read as %v", d)
		}
		if _, ok := bridge.PeerProxyIdle(); ok {
			t.Fatal("the target echoed proxy_idle")
		}
		if target.idle != DefaultIdleTimeout || target.server.IdleTimeout != serverIdleDisabled {
			t.Fatalf("idle %v server %v", target.idle, target.server.IdleTimeout)
		}
	})
	t.Run("30m", func(t *testing.T) {
		target, remote, _ := negotiateProxy(t, func(o *channel.Options) { o.SetProxyIdle(30 * time.Minute) })
		d, ok := remote.PeerProxyIdle()
		if !ok || d != 30*time.Minute || target.idle != 30*time.Minute || target.server.IdleTimeout != serverIdleDisabled {
			t.Fatalf("peer %v %v idle %v server %v", d, ok, target.idle, target.server.IdleTimeout)
		}
	})
	t.Run("disabled", func(t *testing.T) {
		target, remote, _ := negotiateProxy(t, func(o *channel.Options) { o.SetProxyIdle(0) })
		d, ok := remote.PeerProxyIdle()
		if !ok || d != 0 || target.idle != 0 || target.server.IdleTimeout != serverIdleDisabled {
			t.Fatalf("peer %v %v idle %v server %v", d, ok, target.idle, target.server.IdleTimeout)
		}
	})
}

func TestIdleTimeoutStatusSchema(t *testing.T) {
	s, err := jsonschema.For[Status](nil)
	if err != nil {
		t.Fatal(err)
	}
	prop := s.Properties["idle_timeout_ms"]
	const want = "milliseconds without traffic after which a CONNECT tunnel or a plain HTTP body is closed, on both ends; 0 when disabled"
	if prop == nil || prop.Description != want {
		t.Fatalf("schema %+v", prop)
	}
}

// waitClosed returns the closed event recorded after seq.
func waitClosed(t *testing.T, g *Gateway, after uint64) Event {
	t.Helper()
	var found Event
	testutil.WaitFor(t, 5*time.Second, "closed event missing", func() bool {
		st, err := g.Status(StatusInput{AfterSeq: after, MaxEvents: 100})
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range st.Events {
			if e.Result == channel.Closed {
				found = e
				return true
			}
		}
		return false
	})
	return found
}

func TestShortIdleClosesConnectAndHTTP(t *testing.T) {
	// 200ms is kept on the bridge. The hello carries whole seconds, so the target
	// learns 1s. The bridge therefore records the idle close.
	target, g, remote, _ := pairOpt(t, GatewayOptions{Allow: []string{"127.0.0.1:*"}, IdleTimeout: 200 * time.Millisecond})
	if g.idle != 200*time.Millisecond {
		t.Fatalf("bridge idle %v", g.idle)
	}
	if target.idle != time.Second || target.server.IdleTimeout != time.Second {
		t.Fatalf("target idle %v server %v", target.idle, target.server.IdleTimeout)
	}
	d, ok := remote.PeerProxyIdle()
	if !ok || d != time.Second {
		t.Fatalf("hello idle %v %v", d, ok)
	}
	st, err := g.Status(StatusInput{})
	if err != nil || st.IdleTimeoutMS != 200 {
		t.Fatalf("status idle_timeout_ms %d: %v", st.IdleTimeoutMS, err)
	}

	t.Run("connect", func(t *testing.T) {
		ln, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		go func() {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			defer c.Close()
			io.Copy(io.Discard, c)
		}()
		before, err := g.Status(StatusInput{})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		c, err := remote.Dial(ctx, channel.KindConnect, "127.0.0.1", ln.Addr().(*net.TCPAddr).Port, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		c.Write([]byte("x"))
		e := waitClosed(t, g, before.NextSeq)
		if e.Reason != channel.ReasonIdle {
			t.Fatalf("closed %+v", e)
		}
		testutil.WaitFor(t, 5*time.Second, "connection still listed", func() bool {
			st, _ := g.Status(StatusInput{})
			return len(st.Connections) == 0
		})
	})

	t.Run("http", func(t *testing.T) {
		const rest = 1 << 20
		release := make(chan struct{})
		web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", strconv.Itoa(100+rest))
			w.Write(bytes.Repeat([]byte("a"), 100))
			w.(http.Flusher).Flush()
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
			w.Write(make([]byte, rest))
		}))
		defer web.Close()
		before, err := g.Status(StatusInput{})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		port := web.Listener.Addr().(*net.TCPAddr).Port
		c, err := remote.Dial(ctx, channel.KindHTTP, "127.0.0.1", port, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		if _, err = io.WriteString(c, "GET / HTTP/1.1\r\nHost: 127.0.0.1\r\n\r\n"); err != nil {
			t.Fatal(err)
		}
		resp, err := http.ReadResponse(bufio.NewReader(c), nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.ReadFull(resp.Body, make([]byte, 100)); err != nil {
			t.Fatal(err)
		}
		close(release)
		e := waitClosed(t, g, before.NextSeq)
		if e.Reason != channel.ReasonIdle {
			t.Fatalf("closed %+v", e)
		}
	})
}

// proxyCONNECT opens a CONNECT tunnel through the target's HTTP proxy.
func proxyCONNECT(t *testing.T, target *Target, addr string) net.Conn {
	t.Helper()
	u, err := url.Parse(target.URL)
	if err != nil {
		t.Fatal(err)
	}
	c, err := net.Dial("tcp", u.Host)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	if _, err = io.WriteString(c, "CONNECT "+addr+" HTTP/1.1\r\nHost: "+addr+"\r\nProxy-Authorization: "+target.auth+"\r\n\r\n"); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodConnect})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("CONNECT %s", resp.Status)
	}
	return &bufferedConn{Conn: c, r: br}
}

func proxyHTTP(t *testing.T, target *Target) *http.Client {
	t.Helper()
	u, err := url.Parse(target.URL)
	if err != nil {
		t.Fatal(err)
	}
	tr := &http.Transport{Proxy: http.ProxyURL(u), DisableKeepAlives: true}
	t.Cleanup(tr.CloseIdleConnections)
	return &http.Client{Transport: tr}
}

// acceptOne accepts a single connection, reads it, and returns the connection so the test can close it.
func acceptOne(t *testing.T, ln net.Listener) <-chan net.Conn {
	t.Helper()
	ch := make(chan net.Conn, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		ch <- c
		io.Copy(io.Discard, c)
		c.Close()
	}()
	return ch
}

func TestTargetIdleFromHelloCloses(t *testing.T) {
	// The hello floors 200ms to 1s. Lengthening the bridge limit afterwards leaves
	// the target at that 1s, so a stall is closed by the target.
	target, g, _, _ := pairOpt(t, GatewayOptions{Allow: []string{"127.0.0.1:*"}, IdleTimeout: 200 * time.Millisecond})
	g.idle = time.Hour
	if target.idle != time.Second {
		t.Fatalf("target idle %v", target.idle)
	}

	t.Run("connect", func(t *testing.T) {
		ln, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		accepted := acceptOne(t, ln)
		pc := proxyCONNECT(t, target, ln.Addr().String())
		if _, err = pc.Write([]byte("x")); err != nil {
			t.Fatal(err)
		}
		pc.SetReadDeadline(time.Now().Add(4 * time.Second))
		start := time.Now()
		_, err = pc.Read(make([]byte, 1))
		elapsed := time.Since(start)
		if err == nil || errors.Is(err, os.ErrDeadlineExceeded) || elapsed > 3*time.Second {
			t.Fatalf("CONNECT read after %v: %v", elapsed, err)
		}
		select {
		case c := <-accepted:
			c.Close()
		case <-time.After(time.Second):
		}
		testutil.WaitFor(t, 5*time.Second, "connection still listed", func() bool {
			st, _ := g.Status(StatusInput{})
			return len(st.Connections) == 0
		})
		e := waitClosed(t, g, 0)
		if e.Reason != channel.ReasonClosedByPeer {
			t.Fatalf("closed %+v", e)
		}
	})

	t.Run("http", func(t *testing.T) {
		web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "1000000")
			w.Write(bytes.Repeat([]byte("a"), 100))
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		}))
		defer web.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, web.URL, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := proxyHTTP(t, target).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if _, err = io.ReadFull(resp.Body, make([]byte, 100)); err != nil {
			t.Fatal(err)
		}
		start := time.Now()
		_, err = resp.Body.Read(make([]byte, 1))
		elapsed := time.Since(start)
		if err == nil || errors.Is(err, context.DeadlineExceeded) || elapsed > 3*time.Second {
			t.Fatalf("HTTP read after %v: %v", elapsed, err)
		}
	})
}

func TestDisabledIdleLeavesConnectionsOpen(t *testing.T) {
	target, g, remote, _ := pairOpt(t, GatewayOptions{Allow: []string{"127.0.0.1:*"}, NoIdleTimeout: true})
	if g.idle != 0 || target.idle != 0 || target.server.IdleTimeout != serverIdleDisabled {
		t.Fatalf("bridge %v target %v server %v", g.idle, target.idle, target.server.IdleTimeout)
	}
	d, ok := remote.PeerProxyIdle()
	if !ok || d != 0 {
		t.Fatalf("hello idle %v %v", d, ok)
	}
	st, err := g.Status(StatusInput{})
	if err != nil || st.IdleTimeoutMS != 0 {
		t.Fatalf("status idle_timeout_ms %d: %v", st.IdleTimeoutMS, err)
	}

	t.Run("connect", func(t *testing.T) {
		ln, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer ln.Close()
		acceptOne(t, ln)
		pc := proxyCONNECT(t, target, ln.Addr().String())
		if _, err = pc.Write([]byte("x")); err != nil {
			t.Fatal(err)
		}
		pc.SetReadDeadline(time.Now().Add(2 * time.Second))
		_, err = pc.Read(make([]byte, 1))
		if !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatalf("CONNECT read: %v", err)
		}
		st, err := g.Status(StatusInput{})
		if err != nil || len(st.Connections) != 1 {
			t.Fatalf("connections %+v %v", st.Connections, err)
		}
		pc.Close()
		testutil.WaitFor(t, 5*time.Second, "CONNECT still listed", func() bool {
			st, _ := g.Status(StatusInput{})
			return len(st.Connections) == 0
		})
	})

	t.Run("http", func(t *testing.T) {
		web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Length", "1000000")
			w.Write(bytes.Repeat([]byte("b"), 100))
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		}))
		defer web.Close()
		client := proxyHTTP(t, target)
		type result struct{ err error }
		errc := make(chan result, 1)
		ready := make(chan struct{})
		go func() {
			resp, err := client.Get(web.URL)
			if err != nil {
				errc <- result{err}
				return
			}
			defer resp.Body.Close()
			if _, err = io.ReadFull(resp.Body, make([]byte, 100)); err != nil {
				errc <- result{err}
				return
			}
			close(ready)
			_, err = resp.Body.Read(make([]byte, 1))
			errc <- result{err}
		}()
		select {
		case <-ready:
		case r := <-errc:
			t.Fatalf("response did not start: %v", r.err)
		case <-time.After(5 * time.Second):
			t.Fatal("response did not start")
		}
		select {
		case r := <-errc:
			t.Fatalf("body ended while idle was disabled: %v", r.err)
		case <-time.After(2 * time.Second):
		}
		st, err := g.Status(StatusInput{})
		if err != nil || len(st.Connections) != 1 {
			t.Fatalf("connections %+v %v", st.Connections, err)
		}
	})
}
