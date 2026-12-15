package channel

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestSetProxyIdle(t *testing.T) {
	o := &Options{}
	o.SetProxyIdle(200 * time.Millisecond)
	if o.proxyIdle != 1 {
		t.Fatalf("200ms announced as %d seconds", o.proxyIdle)
	}
	o.SetProxyIdle(90 * time.Second)
	if o.proxyIdle != 90 {
		t.Fatalf("90s announced as %d seconds", o.proxyIdle)
	}
	o.SetProxyIdle(30 * time.Minute)
	if o.proxyIdle != 1800 {
		t.Fatalf("30m announced as %d seconds", o.proxyIdle)
	}
	o.SetProxyIdle(0)
	if o.proxyIdle != -1 {
		t.Fatalf("0 announced as %d", o.proxyIdle)
	}
	o.SetProxyIdle(-time.Minute)
	if o.proxyIdle != -1 {
		t.Fatalf("negative announced as %d", o.proxyIdle)
	}
}

// helloBytes is the preamble and hello frame this side would write.
func helloBytes(t *testing.T, opt Options) []byte {
	t.Helper()
	var buf bytes.Buffer
	c := newConn(context.Background(), nil, nil, opt, true)
	defer c.Close()
	c.bw = bufio.NewWriter(&buf)
	if err := c.writeHello(opt.Features); err != nil {
		t.Fatal(err)
	}
	if err := c.bw.Flush(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestProxyIdleHelloJSON(t *testing.T) {
	// A zero ProxyIdle stays out of the payload, including on frames that are not hellos.
	plain, err := json.Marshal(Frame{Version: version, Features: []string{HTTPProxy}})
	if err != nil || bytes.Contains(plain, []byte("proxy_idle")) {
		t.Fatalf("omitted field: %s %v", plain, err)
	}
	off, err := json.Marshal(Frame{ProxyIdle: -1})
	if err != nil || !bytes.Contains(off, []byte(`"proxy_idle":-1`)) {
		t.Fatalf("disabled field: %s %v", off, err)
	}

	set := Options{Features: []string{HTTPProxy}}
	set.SetProxyIdle(30 * time.Second)
	if !bytes.Contains(helloBytes(t, set), []byte(`"proxy_idle":30`)) {
		t.Fatalf("hello %q", helloBytes(t, set))
	}
	disabled := Options{Features: []string{HTTPProxy}}
	disabled.SetProxyIdle(0)
	if !bytes.Contains(helloBytes(t, disabled), []byte(`"proxy_idle":-1`)) {
		t.Fatalf("hello %q", helloBytes(t, disabled))
	}
	absent := Options{Features: []string{HTTPProxy}}
	if bytes.Contains(helloBytes(t, absent), []byte("proxy_idle")) {
		t.Fatalf("hello included an unset proxy_idle: %q", helloBytes(t, absent))
	}
	// The field is only on a bridge hello that asks for the HTTP proxy.
	forward := Options{Features: []string{ForwardLocal}}
	forward.SetProxyIdle(30 * time.Second)
	if bytes.Contains(helloBytes(t, forward), []byte("proxy_idle")) {
		t.Fatalf("hello without the proxy: %q", helloBytes(t, forward))
	}
}

func TestProxyIdleHelloRoundTrip(t *testing.T) {
	proxy := Options{Features: []string{HTTPProxy}}
	t.Run("30m", func(t *testing.T) {
		bridgeOpt := proxy
		bridgeOpt.SetProxyIdle(30 * time.Minute)
		bridge, target := pair(t, bridgeOpt, proxy)
		d, ok := target.PeerProxyIdle()
		if !ok || d != 30*time.Minute {
			t.Fatalf("target peer idle %v %v", d, ok)
		}
		if _, ok := bridge.PeerProxyIdle(); ok {
			t.Fatal("the target echoed proxy_idle")
		}
	})
	t.Run("absent", func(t *testing.T) {
		bridge, target := pair(t, proxy, proxy)
		if d, ok := target.PeerProxyIdle(); ok {
			t.Fatalf("absent field read as %v", d)
		}
		if _, ok := bridge.PeerProxyIdle(); ok {
			t.Fatal("the target echoed proxy_idle")
		}
	})
	t.Run("disabled", func(t *testing.T) {
		bridgeOpt := proxy
		bridgeOpt.SetProxyIdle(0)
		_, target := pair(t, bridgeOpt, proxy)
		d, ok := target.PeerProxyIdle()
		if !ok || d != 0 {
			t.Fatalf("disabled peer idle %v %v", d, ok)
		}
	})
	t.Run("subsecond", func(t *testing.T) {
		bridgeOpt := proxy
		bridgeOpt.SetProxyIdle(200 * time.Millisecond)
		_, target := pair(t, bridgeOpt, proxy)
		d, ok := target.PeerProxyIdle()
		if !ok || d != time.Second {
			t.Fatalf("200ms announced as %v %v", d, ok)
		}
	})
	t.Run("without the http proxy", func(t *testing.T) {
		forward := Options{Features: []string{ForwardLocal}}
		bridgeOpt := forward
		bridgeOpt.SetProxyIdle(30 * time.Minute)
		_, target := pair(t, bridgeOpt, forward)
		if d, ok := target.PeerProxyIdle(); ok {
			t.Fatalf("proxy_idle without the feature: %v", d)
		}
	})
}
