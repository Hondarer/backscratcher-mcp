package tools

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type connectFixture struct {
	srv    *httptest.Server
	caFile string
	port   int
	mu     sync.Mutex
	sni    []string
	hosts  []string
}

// startConnectFixture starts an HTTPS server on 127.0.0.1 whose certificate is for svc.internal.
// "/redir" redirects to https://other.internal:<port>/ and "/self" to https://svc.internal:<port>/.
func startConnectFixture(t *testing.T) *connectFixture {
	t.Helper()
	f := &connectFixture{}
	dir := t.TempDir()
	ca := newTestCert(t, &x509.Certificate{Subject: pkix.Name{CommonName: "test ca"}, IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}, nil)
	srvCert := newTestCert(t, &x509.Certificate{Subject: pkix.Name{CommonName: "svc"}, DNSNames: []string{"svc.internal"},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}, ca)
	f.caFile, _ = ca.writePEM(t, dir, "ca", false)
	f.srv = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.hosts = append(f.hosts, r.Host)
		f.mu.Unlock()
		switch r.URL.Path {
		case "/redir":
			http.Redirect(w, r, "https://other.internal:"+strconv.Itoa(f.port)+"/", http.StatusFound)
		case "/self":
			http.Redirect(w, r, "https://svc.internal:"+strconv.Itoa(f.port)+"/ok", http.StatusFound)
		default:
			io.WriteString(w, "ok")
		}
	}))
	f.srv.TLS = &tls.Config{
		Certificates: []tls.Certificate{{Certificate: [][]byte{srvCert.der}, PrivateKey: srvCert.key}},
		GetConfigForClient: func(h *tls.ClientHelloInfo) (*tls.Config, error) {
			f.mu.Lock()
			f.sni = append(f.sni, h.ServerName)
			f.mu.Unlock()
			return nil, nil
		},
	}
	f.srv.StartTLS()
	t.Cleanup(f.srv.Close)
	u, _ := url.Parse(f.srv.URL)
	f.port, _ = strconv.Atoi(u.Port())
	return f
}

func (f *connectFixture) connectTo() string { return "127.0.0.1:" + strconv.Itoa(f.port) }
func (f *connectFixture) url(path string) string {
	return "https://svc.internal:" + strconv.Itoa(f.port) + path
}

func TestNetRequestHTTPConnectTo(t *testing.T) {
	testutil.NoNames(t)
	f := startConnectFixture(t)
	d := tlsTestDeps()
	_, out, err := d.netRequestHTTP(context.Background(), nil, NetRequestHTTPInput{URL: f.url("/"), ConnectTo: f.connectTo(), CACert: f.caFile})
	if err != nil {
		t.Fatal(err)
	}
	if out.ResponseBody != "ok" || out.TLS == nil || !out.TLS.Verified {
		t.Errorf("out = %+v", out)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sni) == 0 || f.sni[0] != "svc.internal" {
		t.Errorf("SNI = %v, want svc.internal", f.sni)
	}
	if len(f.hosts) == 0 || f.hosts[0] != "svc.internal:"+strconv.Itoa(f.port) {
		t.Errorf("Host = %v", f.hosts)
	}

	// Without connect_to the name does not resolve.
	if _, _, err := d.netRequestHTTP(context.Background(), nil, NetRequestHTTPInput{URL: f.url("/"), CACert: f.caFile}); err == nil {
		t.Error("unresolvable name without connect_to: want error")
	}
}

func TestNetRequestHTTPConnectToPolicy(t *testing.T) {
	f := startConnectFixture(t)
	mk := func(allow string) *Deps {
		p, err := policy.New(policy.Options{AllowHosts: []string{allow}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return &Deps{Cfg: config.Default(), Policy: p}
	}
	in := NetRequestHTTPInput{URL: f.url("/"), ConnectTo: f.connectTo(), CACert: f.caFile}
	if _, out, err := mk(f.connectTo()).netRequestHTTP(context.Background(), nil, in); err != nil || out.ResponseBody != "ok" {
		t.Errorf("destination allowed: out=%+v err=%v", out, err)
	}
	if _, out, err := mk("127.0.0.0/8:"+strconv.Itoa(f.port)).netRequestHTTP(context.Background(), nil, in); err != nil || out.ResponseBody != "ok" {
		t.Errorf("destination allowed by CIDR: out=%+v err=%v", out, err)
	}
	_, _, err := mk("svc.internal:"+strconv.Itoa(f.port)).netRequestHTTP(context.Background(), nil, in)
	if err == nil || !strings.Contains(err.Error(), "policy:") {
		t.Errorf("only the URL host allowed: err = %v, want policy denial", err)
	}
}

func TestNetRequestHTTPConnectToRedirect(t *testing.T) {
	testutil.NoNames(t)
	f := startConnectFixture(t)
	d := tlsTestDeps()
	ctx := context.Background()
	// connect_to does not apply to another host: other.internal does not resolve.
	_, _, err := d.netRequestHTTP(ctx, nil, NetRequestHTTPInput{URL: f.url("/redir"), ConnectTo: f.connectTo(), CACert: f.caFile})
	if err == nil || !strings.Contains(err.Error(), "other.internal") {
		t.Errorf("redirect to another host: err = %v, want a dial error for other.internal", err)
	}
	// A hop to the URL's own host and port uses connect_to again.
	_, out, err := d.netRequestHTTP(ctx, nil, NetRequestHTTPInput{URL: f.url("/self"), ConnectTo: f.connectTo(), CACert: f.caFile})
	if err != nil || out.ResponseBody != "ok" || len(out.Redirects) != 1 {
		t.Errorf("redirect to the same host: out=%+v err=%v", out, err)
	}
	// The policy check of a hop to another host is the normal one.
	p, _ := policy.New(policy.Options{AllowHosts: []string{f.connectTo()}}, nil)
	dp := &Deps{Cfg: config.Default(), Policy: p}
	_, _, err = dp.netRequestHTTP(ctx, nil, NetRequestHTTPInput{URL: f.url("/redir"), ConnectTo: f.connectTo(), CACert: f.caFile})
	if err == nil || !strings.Contains(err.Error(), "policy:") {
		t.Errorf("redirect to a host outside the rules: err = %v", err)
	}
}

func TestNetRequestHTTPConnectToArgErrors(t *testing.T) {
	d := tlsTestDeps()
	for _, tc := range []struct {
		name string
		in   NetRequestHTTPInput
		want string
	}{
		{"proxy", NetRequestHTTPInput{ConnectTo: "127.0.0.1:1", Proxy: "http://proxy:3128"}, "proxy"},
		{"unix_socket", NetRequestHTTPInput{ConnectTo: "127.0.0.1:1", UnixSocket: "/x.sock"}, "unix_socket"},
		{"no port", NetRequestHTTPInput{ConnectTo: "127.0.0.1"}, "HOST:PORT"},
		{"no host", NetRequestHTTPInput{ConnectTo: ":443"}, "HOST:PORT"},
		{"bare IPv6", NetRequestHTTPInput{ConnectTo: "::1"}, "HOST:PORT"},
		{"port 0", NetRequestHTTPInput{ConnectTo: "127.0.0.1:0"}, "1-65535"},
		{"port 65536", NetRequestHTTPInput{ConnectTo: "127.0.0.1:65536"}, "1-65535"},
		{"port text", NetRequestHTTPInput{ConnectTo: "127.0.0.1:http"}, "1-65535"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.in.URL = "http://svc.internal/"
			if _, _, err := d.netRequestHTTP(context.Background(), nil, tc.in); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want %q", err, tc.want)
			}
		})
	}
}
