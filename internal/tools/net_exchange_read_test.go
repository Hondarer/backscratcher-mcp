package tools

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// A read may return its final application bytes together with an error.
type finalReadConn struct {
	net.Conn
	err error
}

func (c finalReadConn) Read(b []byte) (int, error) {
	return copy(b, "x"), c.err
}

func TestNetExchangeFinalRead(t *testing.T) {
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	for _, tc := range []struct {
		err  error
		want string
	}{
		{io.ErrUnexpectedEOF, "unexpected EOF"},
		{&net.OpError{Op: "read", Net: "tcp", Err: io.ErrUnexpectedEOF}, "unexpected EOF"},
		{os.ErrDeadlineExceeded, ""},
		{context.DeadlineExceeded, ""},
	} {
		conn := finalReadConn{Conn: client, err: tc.err}
		var out NetExchangeOutput
		data, err := receive(t.Context(), conn, 16, time.Second, nil, &out)
		if err != nil || out.ReadError != tc.want || out.ClosedByPeer || string(data) != "x" {
			t.Errorf("read returned %v: data=%q out=%+v err=%v", tc.err, data, out, err)
		}
	}
}

// serveExchange accepts one connection and reports server errors even when the tool call fails.
func serveExchange(t *testing.T, ln net.Listener, serve func(net.Conn) error) {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			defer conn.Close()
			err = conn.SetDeadline(time.Now().Add(10 * time.Second))
			if err == nil {
				err = serve(conn)
			}
		}
		done <- err
	}()
	t.Cleanup(func() {
		ln.Close()
		if err := <-done; err != nil {
			t.Errorf("exchange server: %v", err)
		}
	})
}

func exchangeTCP(t *testing.T, in NetExchangeInput, serve func(net.Conn) error) (NetExchangeOutput, error) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	serveExchange(t, ln, serve)
	in.Host, in.Port = "127.0.0.1", ln.Addr().(*net.TCPAddr).Port
	_, out, err := tlsTestDeps().netExchange(t.Context(), nil, in)
	return out, err
}

func exchangeTLSConfig(t *testing.T, auth tls.ClientAuthType) *tls.Config {
	t.Helper()
	cert := newTestCert(t, &x509.Certificate{DNSNames: []string{"localhost"}}, nil)
	return &tls.Config{
		Certificates: []tls.Certificate{{Certificate: [][]byte{cert.der}, PrivateKey: cert.key}},
		MinVersion:   tls.VersionTLS13,
		MaxVersion:   tls.VersionTLS13,
		ClientAuth:   auth,
	}
}

func TestNetExchangeReadEnd(t *testing.T) {
	const response = "hello"
	for _, tc := range []struct {
		name     string
		secure   bool
		auth     tls.ClientAuthType
		send     string
		reply    string
		reset    bool
		stayOpen bool
	}{
		{name: "T1_TCP_empty_reset", send: "ping", reset: true},
		{name: "T2_TCP_reply_reset", reply: response, reset: true},
		{name: "T3_TCP_peer_close", reply: response},
		{name: "T4_TCP_idle", reply: response, stayOpen: true},
		{name: "T5_TLS_empty_reset", secure: true, send: "ping", reset: true},
		{name: "T6_TLS_cert_request_empty_reset", secure: true, auth: tls.RequestClientCert, send: "ping", reset: true},
		{name: "T7_TLS_cert_request_reply_reset", secure: true, auth: tls.RequestClientCert, reply: response, reset: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := NetExchangeInput{Send: tc.send, TLS: tc.secure, Insecure: tc.secure, IdleMs: 3000}
			if tc.stayOpen {
				in.IdleMs = 100
			}
			var conf *tls.Config
			if tc.secure {
				conf = exchangeTLSConfig(t, tc.auth)
			}
			out, err := exchangeTCP(t, in, func(raw net.Conn) error {
				conn := raw
				if conf != nil {
					conn = tls.Server(raw, conf)
				}
				if tc.send != "" {
					if _, err := io.CopyN(io.Discard, conn, int64(len(tc.send))); err != nil {
						return err
					}
				}
				if tc.reply != "" {
					if _, err := io.WriteString(conn, tc.reply); err != nil {
						return err
					}
				}
				if tc.stayOpen {
					_, err := io.Copy(io.Discard, conn)
					return err
				}
				if tc.reset {
					if tc.reply != "" {
						time.Sleep(300 * time.Millisecond)
					}
					return raw.(*net.TCPConn).SetLinger(0)
				}
				return nil
			})
			if tc.auth == tls.RequestClientCert && tc.reply == "" {
				const prefix = "connection reset by the server after the TLS handshake (the server may have rejected the client certificate): "
				if err == nil || !strings.HasPrefix(err.Error(), prefix) || err.Error() == prefix {
					t.Fatalf("expected certificate rejection hint and OS error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if out.Received != tc.reply && !(runtime.GOOS == "windows" && tc.reset && out.Received == "") {
				t.Errorf("received %q, want %q", out.Received, tc.reply)
			}
			if out.ReceivedBytes != len(out.Received) {
				t.Errorf("received_bytes = %d for %q", out.ReceivedBytes, out.Received)
			}
			wantClose := !tc.reset && !tc.stayOpen
			if (out.ReadError != "") != tc.reset || strings.Contains(out.ReadError, "127.0.0.1") || out.ClosedByPeer != wantClose {
				t.Errorf("unexpected read status: %+v", out)
			}
			wire, err := json.Marshal(out)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(wire), `"read_error":`) != tc.reset ||
				strings.Contains(string(wire), `"closed_by_peer":`) != wantClose {
				t.Errorf("unexpected read status in %s", wire)
			}
		})
	}
}

// delayClientFlightConn delays the first read following a server write. The ClientHello is
// processed immediately so the client can finish its handshake and send before rejection.
type delayClientFlightConn struct {
	net.Conn
	delay time.Duration
	wrote bool
}

func (c *delayClientFlightConn) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	if n > 0 {
		c.wrote = true
	}
	return n, err
}

func (c *delayClientFlightConn) Read(b []byte) (int, error) {
	if c.wrote && c.delay > 0 {
		time.Sleep(c.delay)
		c.delay = 0
	}
	return c.Conn.Read(b)
}

func TestNetExchangeDelayedCertRejection(t *testing.T) {
	// T8: a late rejection can surface as a TLS alert or a transport reset.
	conf := exchangeTLSConfig(t, tls.RequireAndVerifyClientCert)
	in := NetExchangeInput{TLS: true, Insecure: true, Send: "ping", IdleMs: 3000}
	out, err := exchangeTCP(t, in, func(raw net.Conn) error {
		conn := tls.Server(&delayClientFlightConn{Conn: raw, delay: 400 * time.Millisecond}, conf)
		err := conn.Handshake()
		if err == nil || !strings.Contains(err.Error(), "client didn't provide a certificate") {
			return fmt.Errorf("expected missing client certificate, got %v", err)
		}
		return nil
	})
	if err == nil || !(isTLSAlert(err) || strings.Contains(err.Error(), "the server may have rejected the client certificate")) {
		t.Fatalf("expected rejection alert or reset, got out=%+v err=%v", out, err)
	}
}

// A server that resets the connection instead of sending an alert, while net_check and net_exchange
// wait for its verdict on the client certificate.
func TestClientCertVerdictReset(t *testing.T) {
	const prefix = "connection reset by the server after the TLS handshake (the server may have rejected the client certificate): "
	conf := exchangeTLSConfig(t, tls.RequestClientCert)
	reset := func(raw net.Conn) error {
		if err := tls.Server(raw, conf).Handshake(); err != nil {
			return err
		}
		return raw.(*net.TCPConn).SetLinger(0)
	}
	check := func(t *testing.T, got string) {
		t.Helper()
		if cause, ok := strings.CutPrefix(got, prefix); !ok || cause == "" || strings.Contains(cause, "127.0.0.1") {
			t.Errorf("error = %q, want the certificate rejection hint and the OS error", got)
		}
	}
	t.Run("net_check", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		serveExchange(t, ln, reset)
		_, out, err := tlsTestDeps().netCheck(t.Context(), nil, NetCheckInput{Targets: []string{ln.Addr().String()}, TLS: true})
		if err != nil {
			t.Fatal(err)
		}
		r := out.Results[0]
		check(t, r.Error)
		if r.TLS == nil || r.TLS.Version != "TLS 1.3" {
			t.Errorf("tls = %+v, want the details of the handshake", r.TLS)
		}
	})
	for _, send := range []string{"", "ping"} {
		t.Run("net_exchange send="+send, func(t *testing.T) {
			_, err := exchangeTCP(t, NetExchangeInput{TLS: true, Insecure: true, Send: send, IdleMs: 3000}, reset)
			if err == nil {
				t.Fatal("net_exchange succeeded")
			}
			check(t, err.Error())
		})
	}
}

func TestNetExchangeServerFirstCloseWrite(t *testing.T) {
	// T9: the server waits for EOF before it sends the final reply.
	conf := exchangeTLSConfig(t, tls.RequestClientCert)
	in := NetExchangeInput{TLS: true, Insecure: true, Send: "ping", CloseWrite: true, TimeoutSec: 10}
	start := time.Now()
	out, err := exchangeTCP(t, in, func(raw net.Conn) error {
		conn := tls.Server(raw, conf)
		if _, err := io.WriteString(conn, "hello"); err != nil {
			return err
		}
		request, err := io.ReadAll(conn)
		if err != nil {
			return err
		}
		if string(request) != in.Send {
			return fmt.Errorf("got request %q", request)
		}
		if _, err := io.WriteString(conn, "bye"); err != nil {
			return err
		}
		return conn.Close()
	})
	if err != nil || out.Received != "hellobye" || !out.ClosedByPeer || out.ReadError != "" {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	if elapsed := time.Since(start); elapsed >= 5*time.Second {
		t.Errorf("close_write exchange took %v", elapsed)
	}
}
