package tools

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// startChainServer starts an HTTP/2 capable TLS server whose leaf (IP SAN 127.0.0.1) is issued by a
// private CA and which sends the leaf and the CA.
func startChainServer(t *testing.T, h2 bool) (port int, leaf, ca *testCert) {
	t.Helper()
	ca = newTestCert(t, &x509.Certificate{Subject: pkix.Name{CommonName: "chain ca"}, IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}, nil)
	leaf = newTestCert(t, &x509.Certificate{Subject: pkix.Name{CommonName: "chain leaf"}, DNSNames: []string{"leaf.internal"},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}, ca)
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{leaf.der, ca.der}, PrivateKey: leaf.key}}}
	srv.EnableHTTP2 = h2
	srv.StartTLS()
	t.Cleanup(srv.Close)
	_, ps, _ := net.SplitHostPort(srv.Listener.Addr().String())
	port, _ = strconv.Atoi(ps)
	return port, leaf, ca
}

func fingerprint(c *testCert) string {
	sum := sha256.Sum256(c.der)
	return hex.EncodeToString(sum[:])
}

func TestNetCheckTLSInfo(t *testing.T) {
	port, leaf, ca := startChainServer(t, true)
	d := tlsTestDeps()
	target := "127.0.0.1:" + strconv.Itoa(port)
	_, out, err := d.netCheck(context.Background(), nil, NetCheckInput{Targets: []string{target}, TLS: true})
	if err != nil {
		t.Fatal(err)
	}
	r := out.Results[0]
	if r.Error != "" || r.TLS == nil {
		t.Fatalf("result = %+v", r)
	}
	ti := r.TLS
	if ti.ALPN != "h2" {
		t.Errorf("alpn = %q, want h2", ti.ALPN)
	}
	if !strings.HasPrefix(ti.CipherSuite, "TLS_") {
		t.Errorf("cipher_suite = %q", ti.CipherSuite)
	}
	if got := strings.Join(ti.IPSANs, ","); got != "127.0.0.1,::1" {
		t.Errorf("ip_sans = %q", got)
	}
	if ti.SHA256 != fingerprint(leaf) {
		t.Errorf("sha256 = %q, want %q", ti.SHA256, fingerprint(leaf))
	}
	if ti.Chain != nil {
		t.Errorf("chain without tls_chain: %+v", ti.Chain)
	}

	_, out, err = d.netCheck(context.Background(), nil, NetCheckInput{Targets: []string{target}, TLS: true, TLSChain: true})
	if err != nil {
		t.Fatal(err)
	}
	chain := out.Results[0].TLS.Chain
	if len(chain) != 2 {
		t.Fatalf("chain = %+v", chain)
	}
	if chain[0].SHA256 != fingerprint(leaf) || chain[0].IsCA || !strings.Contains(chain[0].Subject, "chain leaf") || !strings.Contains(chain[0].Issuer, "chain ca") {
		t.Errorf("chain[0] = %+v", chain[0])
	}
	if chain[1].SHA256 != fingerprint(ca) || !chain[1].IsCA || chain[1].NotBefore == "" || chain[1].NotAfter == "" {
		t.Errorf("chain[1] = %+v", chain[1])
	}
}

func TestNetCheckALPNHTTP11(t *testing.T) {
	port, _, _ := startChainServer(t, false)
	_, out, err := tlsTestDeps().netCheck(context.Background(), nil, NetCheckInput{Targets: []string{"127.0.0.1:" + strconv.Itoa(port)}, TLS: true})
	if err != nil {
		t.Fatal(err)
	}
	if r := out.Results[0]; r.TLS == nil || r.TLS.ALPN != "" && r.TLS.ALPN != "http/1.1" {
		t.Errorf("tls = %+v", r.TLS)
	}
}

func TestNetCheckTLSChainRequiresTLS(t *testing.T) {
	_, _, err := tlsTestDeps().netCheck(context.Background(), nil, NetCheckInput{Targets: []string{"127.0.0.1:1"}, TLSChain: true})
	if err == nil || !strings.Contains(err.Error(), "tls_chain") {
		t.Errorf("err = %v", err)
	}
}

func TestTLSInfoFromHTTPSServer(t *testing.T) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	conn, err := tls.Dial("tcp", srv.Listener.Addr().String(), &tls.Config{InsecureSkipVerify: true, NextProtos: []string{"h2"}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	cs := conn.ConnectionState()
	info := tlsInfo(&cs, "127.0.0.1", nil)
	sum := sha256.Sum256(srv.Certificate().Raw)
	if info.ALPN != "h2" || info.CipherSuite == "" || info.SHA256 != hex.EncodeToString(sum[:]) || len(info.IPSANs) == 0 {
		t.Errorf("info = %+v", info)
	}
}
