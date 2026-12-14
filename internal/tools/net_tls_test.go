package tools

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

type testCert struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
	der  []byte
}

func newTestCert(t *testing.T, tmpl *x509.Certificate, parent *testCert) *testCert {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl.SerialNumber, _ = rand.Int(rand.Reader, big.NewInt(1<<60))
	tmpl.NotBefore, tmpl.NotAfter = time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
	signer, signKey := tmpl, key
	if parent != nil {
		signer, signKey = parent.cert, parent.key
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, signer, &key.PublicKey, signKey)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := x509.ParseCertificate(der)
	return &testCert{c, key, der}
}

func (c *testCert) writePEM(t *testing.T, dir, name string, withKey bool) (certFile, keyFile string) {
	t.Helper()
	certFile = filepath.Join(dir, name+".pem")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if withKey {
		kd, _ := x509.MarshalPKCS8PrivateKey(c.key)
		keyFile = filepath.Join(dir, name+".key")
		if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: kd}), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return
}

type tlsFixture struct {
	port                      int
	dir                       string
	caFile, certFile, keyFile string
	mu                        sync.Mutex
	sni                       []string
}

func (f *tlsFixture) lastSNI() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sni) == 0 {
		return ""
	}
	return f.sni[len(f.sni)-1]
}

// startTLSFixture starts a TLS server on 127.0.0.1 whose certificate is for svc.internal and
// issued by a private CA. It sends "hello" after the handshake.
func startTLSFixture(t *testing.T, requireClientCert bool) *tlsFixture {
	t.Helper()
	return startTLSFixtureWith(t, tlsFixtureOpts{requireClientCert: requireClientCert})
}

// tlsFixtureOpts selects the server behavior: the client certificate requirement, the highest TLS
// version (0 is the default) and whether the server stays silent after the handshake.
type tlsFixtureOpts struct {
	requireClientCert bool
	maxVersion        uint16
	silent            bool
}

func startTLSFixtureWith(t *testing.T, o tlsFixtureOpts) *tlsFixture {
	t.Helper()
	f := &tlsFixture{dir: t.TempDir()}
	ca := newTestCert(t, &x509.Certificate{Subject: pkix.Name{CommonName: "test ca"}, IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}, nil)
	srvCert := newTestCert(t, &x509.Certificate{Subject: pkix.Name{CommonName: "svc"}, DNSNames: []string{"svc.internal"},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}, ca)
	cli := newTestCert(t, &x509.Certificate{Subject: pkix.Name{CommonName: "client"},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}, ca)
	f.caFile, _ = ca.writePEM(t, f.dir, "ca", false)
	f.certFile, f.keyFile = cli.writePEM(t, f.dir, "client", true)

	pool := x509.NewCertPool()
	pool.AddCert(ca.cert)
	conf := &tls.Config{
		Certificates: []tls.Certificate{{Certificate: [][]byte{srvCert.der}, PrivateKey: srvCert.key}},
		GetConfigForClient: func(h *tls.ClientHelloInfo) (*tls.Config, error) {
			f.mu.Lock()
			f.sni = append(f.sni, h.ServerName)
			f.mu.Unlock()
			return nil, nil
		},
	}
	conf.MaxVersion = o.maxVersion
	if o.requireClientCert {
		conf.ClientAuth = tls.RequireAndVerifyClientCert
		conf.ClientCAs = pool
	}
	ln, err := tls.Listen("tcp", "127.0.0.1:0", conf)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	f.port = ln.Addr().(*net.TCPAddr).Port
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				if err := c.(*tls.Conn).Handshake(); err != nil {
					return
				}
				if o.silent {
					time.Sleep(2 * time.Second)
					return
				}
				c.Write([]byte("hello"))
				time.Sleep(50 * time.Millisecond)
			}()
		}
	}()
	return f
}

func tlsTestDeps() *Deps {
	return &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
}

func TestNetExchangeTLSArgs(t *testing.T) {
	ctx := context.Background()
	d := tlsTestDeps()
	f := startTLSFixture(t, false)
	base := func() NetExchangeInput {
		return NetExchangeInput{Host: "127.0.0.1", Port: f.port, TLS: true, ServerName: "svc.internal", IdleMs: 300, TimeoutSec: 5}
	}

	t.Run("ca_cert verifies without insecure", func(t *testing.T) {
		in := base()
		in.CACert = f.caFile
		_, out, err := d.netExchange(ctx, nil, in)
		if err != nil {
			t.Fatal(err)
		}
		if out.Received != "hello" || out.TLS == nil || !out.TLS.Verified {
			t.Errorf("out = %+v tls=%+v", out, out.TLS)
		}
		if got := f.lastSNI(); got != "svc.internal" {
			t.Errorf("SNI = %q", got)
		}
	})
	t.Run("without ca_cert verification fails", func(t *testing.T) {
		if _, _, err := d.netExchange(ctx, nil, base()); err == nil || !strings.Contains(err.Error(), "certificate") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("server_name mismatch fails", func(t *testing.T) {
		in := base()
		in.CACert, in.ServerName = f.caFile, "other.internal"
		if _, _, err := d.netExchange(ctx, nil, in); err == nil || !strings.Contains(err.Error(), "other.internal") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("insecure reports verify_error", func(t *testing.T) {
		in := base()
		in.Insecure = true
		_, out, err := d.netExchange(ctx, nil, in)
		if err != nil {
			t.Fatal(err)
		}
		if out.TLS.Verified || out.TLS.VerifyError == "" {
			t.Errorf("tls = %+v", out.TLS)
		}
	})
}

func TestNetExchangeClientCert(t *testing.T) {
	ctx := context.Background()
	d := tlsTestDeps()
	f := startTLSFixture(t, true)
	in := NetExchangeInput{Host: "127.0.0.1", Port: f.port, TLS: true, ServerName: "svc.internal", CACert: f.caFile, IdleMs: 300, TimeoutSec: 5}

	// TLS 1.3 reports the rejected client certificate as an alert after the handshake.
	_, out, err := d.netExchange(ctx, nil, in)
	if err == nil || !strings.Contains(err.Error(), "tls: ") || out.Received != "" {
		t.Errorf("without client certificate: out=%+v err=%v", out, err)
	}
	in.Send = "ping"
	if _, _, err := d.netExchange(ctx, nil, in); err == nil || !strings.Contains(err.Error(), "tls: ") {
		t.Errorf("without client certificate, with send: err=%v", err)
	}
	in.Send = ""
	in.ClientCert, in.ClientKey = f.certFile, f.keyFile
	_, out, err = d.netExchange(ctx, nil, in)
	if err != nil || out.Received != "hello" {
		t.Errorf("with client certificate: out=%+v err=%v", out, err)
	}
}

func TestNetCheckClientCert(t *testing.T) {
	ctx := context.Background()
	d := tlsTestDeps()
	f := startTLSFixture(t, true)
	in := NetCheckInput{Targets: []string{"127.0.0.1:" + strconv.Itoa(f.port)}, TLS: true, CACert: f.caFile, ServerName: "svc.internal"}

	_, out, err := d.netCheck(ctx, nil, in)
	if err != nil {
		t.Fatal(err)
	}
	r := out.Results[0]
	if !strings.Contains(r.Error, "tls: ") || r.TLS == nil || !r.TLS.Verified {
		t.Errorf("without client certificate: %+v", r)
	}
	in.ClientCert, in.ClientKey = f.certFile, f.keyFile
	_, out, err = d.netCheck(ctx, nil, in)
	if err != nil {
		t.Fatal(err)
	}
	if r := out.Results[0]; r.Error != "" || r.TLS == nil {
		t.Errorf("with client certificate: %+v", r)
	}
}

func TestNetCheckNoCertRequestDoesNotWait(t *testing.T) {
	ctx := context.Background()
	d := tlsTestDeps()
	// Count the waits instead of measuring the time: the elapsed time of net_check also includes
	// one-time costs such as loading the system certificate pool.
	var waits atomic.Int32
	old := clientCertVerdict
	clientCertVerdict = func(ctx context.Context, conn net.Conn, connect time.Duration) ([]byte, error) {
		waits.Add(1)
		return old(ctx, conn, connect)
	}
	t.Cleanup(func() { clientCertVerdict = old })
	check := func(f *tlsFixture, in NetCheckInput) NetCheckResult {
		t.Helper()
		in.Targets, in.TLS, in.CACert, in.ServerName = []string{"127.0.0.1:" + strconv.Itoa(f.port)}, true, f.caFile, "svc.internal"
		_, out, err := d.netCheck(ctx, nil, in)
		if err != nil {
			t.Fatal(err)
		}
		return out.Results[0]
	}
	// The server never sends data. Without a certificate request, net_check must not wait.
	r := check(startTLSFixtureWith(t, tlsFixtureOpts{silent: true}), NetCheckInput{})
	if r.Error != "" || r.TLS == nil || r.TLS.Version != "TLS 1.3" {
		t.Fatalf("result = %+v", r)
	}
	if n := waits.Load(); n != 0 {
		t.Errorf("net_check waited %d times although no client certificate was requested", n)
	}
	// Control: when a certificate is requested and accepted, net_check waits for the verdict.
	f := startTLSFixtureWith(t, tlsFixtureOpts{requireClientCert: true, silent: true})
	if r := check(f, NetCheckInput{ClientCert: f.certFile, ClientKey: f.keyFile}); r.Error != "" {
		t.Errorf("accepted client certificate: %+v", r)
	}
	if n := waits.Load(); n != 1 {
		t.Errorf("net_check waited %d times for a requested client certificate, want 1", n)
	}
}

func TestNetTLS12ClientCertRejected(t *testing.T) {
	ctx := context.Background()
	d := tlsTestDeps()
	f := startTLSFixtureWith(t, tlsFixtureOpts{requireClientCert: true, maxVersion: tls.VersionTLS12})
	_, _, err := d.netExchange(ctx, nil, NetExchangeInput{Host: "127.0.0.1", Port: f.port, TLS: true, ServerName: "svc.internal", CACert: f.caFile, IdleMs: 300, TimeoutSec: 5})
	if err == nil || !strings.HasPrefix(err.Error(), "tls handshake: ") {
		t.Errorf("net_exchange err = %v", err)
	}
	_, out, err := d.netCheck(ctx, nil, NetCheckInput{Targets: []string{"127.0.0.1:" + strconv.Itoa(f.port)}, TLS: true, CACert: f.caFile, ServerName: "svc.internal"})
	if err != nil {
		t.Fatal(err)
	}
	if r := out.Results[0]; !strings.HasPrefix(r.Error, "tls handshake: ") {
		t.Errorf("net_check result = %+v", r)
	}
}

func TestNetCheckTLSArgs(t *testing.T) {
	ctx := context.Background()
	d := tlsTestDeps()
	f := startTLSFixture(t, false)
	target := "127.0.0.1:" + strconv.Itoa(f.port)

	run := func(in NetCheckInput) NetCheckResult {
		t.Helper()
		in.Targets = []string{target}
		_, out, err := d.netCheck(ctx, nil, in)
		if err != nil {
			t.Fatal(err)
		}
		r := out.Results[0]
		if r.Error != "" || r.TLS == nil {
			t.Fatalf("result = %+v", r)
		}
		return r
	}

	r := run(NetCheckInput{TLS: true, CACert: f.caFile, ServerName: "svc.internal"})
	if !r.TLS.Verified || r.TLS.VerifyError != "" {
		t.Errorf("tls = %+v", r.TLS)
	}
	if got := f.lastSNI(); got != "svc.internal" {
		t.Errorf("SNI = %q", got)
	}
	r = run(NetCheckInput{TLS: true, CACert: f.caFile, ServerName: "other.internal"})
	if r.TLS.Verified || !strings.Contains(r.TLS.VerifyError, "other.internal") {
		t.Errorf("name mismatch: tls = %+v", r.TLS)
	}
	r = run(NetCheckInput{TLS: true, ServerName: "svc.internal"})
	if r.TLS.Verified || r.TLS.VerifyError == "" {
		t.Errorf("without ca_cert: tls = %+v", r.TLS)
	}
	// An IP address target without server_name verifies the IP and sends no SNI.
	r = run(NetCheckInput{TLS: true, CACert: f.caFile})
	if r.TLS.Verified {
		t.Errorf("IP without server_name: tls = %+v", r.TLS)
	}
	if got := f.lastSNI(); got != "" {
		t.Errorf("SNI = %q", got)
	}
	// An https:// target uses TLS without tls: true and accepts the TLS arguments.
	_, out, err := d.netCheck(ctx, nil, NetCheckInput{Targets: []string{"https://" + target}, CACert: f.caFile, ServerName: "svc.internal"})
	if err != nil {
		t.Fatal(err)
	}
	if r := out.Results[0]; r.TLS == nil || !r.TLS.Verified {
		t.Errorf("https target: result = %+v", r)
	}
}

func TestNetTLSArgErrors(t *testing.T) {
	ctx := context.Background()
	d := tlsTestDeps()
	f := startTLSFixture(t, false)
	for _, tc := range []struct {
		name string
		ex   NetExchangeInput
		ck   NetCheckInput
		want string
	}{
		{"ca_cert without tls", NetExchangeInput{CACert: f.caFile}, NetCheckInput{CACert: f.caFile}, "requires tls"},
		{"server_name without tls", NetExchangeInput{ServerName: "x"}, NetCheckInput{ServerName: "x"}, "requires tls"},
		{"client_cert only", NetExchangeInput{TLS: true, ClientCert: f.certFile}, NetCheckInput{TLS: true, ClientCert: f.certFile}, "together"},
		{"client_key only", NetExchangeInput{TLS: true, ClientKey: f.keyFile}, NetCheckInput{TLS: true, ClientKey: f.keyFile}, "together"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.ex.Port = f.port
			tc.ck.Targets = []string{"127.0.0.1:" + strconv.Itoa(f.port)}
			if _, _, err := d.netExchange(ctx, nil, tc.ex); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("net_exchange err = %v", err)
			}
			if _, _, err := d.netCheck(ctx, nil, tc.ck); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("net_check err = %v", err)
			}
		})
	}
}

func TestNetTLSPathPolicy(t *testing.T) {
	allowed, other := t.TempDir(), t.TempDir()
	p, err := policy.New(policy.Options{AllowPaths: []string{allowed}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Cfg: config.Default(), Policy: p}
	in := func(ca, cert, key string) (NetExchangeInput, NetCheckInput) {
		return NetExchangeInput{TLS: true, CACert: ca, ClientCert: cert, ClientKey: key}, NetCheckInput{TLS: true, CACert: ca, ClientCert: cert, ClientKey: key}
	}
	in1, in2 := in(filepath.Join(allowed, "ca.pem"), filepath.Join(allowed, "c.pem"), filepath.Join(allowed, "k.pem"))
	if err := d.checkPolicy(in1); err != nil {
		t.Errorf("allowed net_exchange: %v", err)
	}
	if err := d.checkPolicy(in2); err != nil {
		t.Errorf("allowed net_check: %v", err)
	}
	for _, pos := range []int{0, 1, 2} {
		paths := []string{filepath.Join(allowed, "a"), filepath.Join(allowed, "b"), filepath.Join(allowed, "c")}
		paths[pos] = filepath.Join(other, "x.pem")
		in1, in2 := in(paths[0], paths[1], paths[2])
		if err := d.checkPolicy(in1); err == nil {
			t.Errorf("net_exchange path %d outside allowed: want denial", pos)
		}
		if err := d.checkPolicy(in2); err == nil {
			t.Errorf("net_check path %d outside allowed: want denial", pos)
		}
	}
}
