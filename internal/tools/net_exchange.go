package tools

import (
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"regexp"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// ---- net_exchange ----

// NetExchangeInput is the input of net_exchange.
type NetExchangeInput struct {
	Host             string `json:"host,omitempty" jsonschema:"host name or IP address (default localhost)"`
	Port             int    `json:"port,omitempty" jsonschema:"TCP port (required unless unix_socket is set)"`
	UnixSocket       string `json:"unix_socket,omitempty" jsonschema:"Unix domain socket path to connect to instead of host:port"`
	TLS              bool   `json:"tls,omitempty" jsonschema:"use TLS"`
	Insecure         bool   `json:"insecure,omitempty" jsonschema:"with tls: skip certificate verification"`
	CACert           string `json:"ca_cert,omitempty" jsonschema:"with tls: remote PEM file with additional trusted CA certificates"`
	ClientCert       string `json:"client_cert,omitempty" jsonschema:"with tls: remote PEM client certificate for mTLS (requires client_key)"`
	ClientKey        string `json:"client_key,omitempty" jsonschema:"with tls: remote PEM private key for client_cert"`
	ServerName       string `json:"server_name,omitempty" jsonschema:"with tls: name sent as SNI and verified in the certificate (default host)"`
	Send             string `json:"send,omitempty" jsonschema:"data to send after connecting, e.g. \"PING\\r\\n\""`
	SendEncoding     string `json:"send_encoding,omitempty" jsonschema:"text (default) or base64"`
	CloseWrite       bool   `json:"close_write,omitempty" jsonschema:"half-close the write side after sending"`
	Until            string `json:"until,omitempty" jsonschema:"stop reading once received data matches this regex"`
	IdleMs           int    `json:"idle_ms,omitempty" jsonschema:"stop reading after this many ms of silence (default 1000; max: --max-timeout, larger values are an error)"`
	TimeoutSec       int    `json:"timeout_sec,omitempty" jsonschema:"overall timeout in seconds (default 10; max: --max-timeout, larger values are an error)"`
	MaxBytes         int    `json:"max_bytes,omitempty" jsonschema:"max bytes to receive (default and max: 3/4 of the server output limit; larger values are an error)"`
	ReceivedEncoding string `json:"received_encoding,omitempty" jsonschema:"auto (default: text if valid UTF-8, else base64), text or base64"`
}

// HandlerChecks reports that the handler checks the destination or the Unix socket.
func (NetExchangeInput) HandlerChecks() handlerChecks {
	return handlerChecks{hosts: true, sockets: true}
}

// PathArgs passes the certificate files read to the policy check.
func (in NetExchangeInput) PathArgs() (read, write []string) {
	return tlsFileArgs(in.CACert, in.ClientCert, in.ClientKey), nil
}

// AuditArgs redacts Send for audit logging.
func (in NetExchangeInput) AuditArgs() any {
	in.Send = redactedLen(in.Send)
	return in
}

// NetExchangeOutput is the output of net_exchange.
type NetExchangeOutput struct {
	RemoteAddr       string   `json:"remote_addr"`
	Sent             int      `json:"sent_bytes"`
	Received         string   `json:"received"`
	ReceivedEncoding string   `json:"received_encoding"`
	ReceivedBytes    int      `json:"received_bytes"`
	Matched          bool     `json:"matched,omitempty" jsonschema:"until matched"`
	ClosedByPeer     bool     `json:"closed_by_peer,omitempty"`
	ReadError        string   `json:"read_error,omitempty" jsonschema:"the read error that ended receiving, other than a normal close or a timeout (for example a connection reset); received holds the data read before it"`
	Truncated        bool     `json:"truncated,omitempty" jsonschema:"stopped at max_bytes"`
	TLS              *TLSInfo `json:"tls,omitempty"`
	DurationMs       int64    `json:"duration_ms"`
}

func (d *Deps) netExchange(ctx context.Context, _ *mcp.CallToolRequest, in NetExchangeInput) (*mcp.CallToolResult, NetExchangeOutput, error) {
	if d.Policy.ReadOnly && in.Send != "" {
		return nil, NetExchangeOutput{}, failure.Errorf(failure.Denied, "policy: the target is read-only (started without --allow-write), so net_exchange cannot send data (only reading what the server sends first)")
	}
	ta := tlsArgs{Insecure: in.Insecure, CACert: in.CACert, ClientCert: in.ClientCert, ClientKey: in.ClientKey, ServerName: in.ServerName}
	if err := ta.requireTLS(in.TLS); err != nil {
		return nil, NetExchangeOutput{}, err
	}
	var tlsConf *tls.Config
	if in.TLS {
		var err error
		if tlsConf, err = ta.config(); err != nil {
			return nil, NetExchangeOutput{}, err
		}
	}
	until, err := compileUntil(in.Until)
	if err != nil {
		return nil, NetExchangeOutput{}, err
	}
	send, err := decodeData("send", in.SendEncoding, "", in.Send)
	if err != nil {
		return nil, NetExchangeOutput{}, err
	}
	recvEnc, err := dataEncodingArg("received", in.ReceivedEncoding, "auto", "", "auto", "text", "base64")
	if err != nil {
		return nil, NetExchangeOutput{}, err
	}

	timeout, err := d.Cfg.TimeoutArg("timeout_sec", in.TimeoutSec, time.Second, 10*time.Second)
	if err != nil {
		return nil, NetExchangeOutput{}, err
	}
	idle, err := d.Cfg.TimeoutArg("idle_ms", in.IdleMs, time.Millisecond, time.Second)
	if err != nil {
		return nil, NetExchangeOutput{}, err
	}
	maxBytes, err := boundedArg("max_bytes", in.MaxBytes, d.base64Budget(), d.base64Budget(), "3/4 of --max-output")
	if err != nil {
		return nil, NetExchangeOutput{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	host := cmp.Or(in.Host, "localhost")
	network, addr, err := d.exchangeAddress(in, host)
	if err != nil {
		return nil, NetExchangeOutput{}, err
	}

	start := time.Now()
	conn, err := d.Policy.DialContext(ctx, network, addr)
	if err != nil {
		return nil, NetExchangeOutput{}, err
	}
	connectTime := time.Since(start)
	defer conn.Close()
	out := NetExchangeOutput{RemoteAddr: conn.RemoteAddr().String()}
	var tls13CertRequested bool
	if in.TLS {
		var requested atomic.Bool
		tc, info, err := handshakeTLS(ctx, conn, host, in.ServerName, clientCertRequestConfig(tlsConf, &requested))
		if err != nil {
			return nil, NetExchangeOutput{}, err
		}
		out.TLS = info
		conn = tc
		// In TLS 1.3 a rejected client certificate arrives after the handshake. Wait for it before
		// sending, as net_check does: once data is sent to a server that has closed, some systems
		// (Windows) reset the connection and the alert is lost.
		tls13CertRequested = requested.Load() && tc.ConnectionState().Version == tls.VersionTLS13
		if tls13CertRequested {
			first, err := clientCertVerdict(ctx, tc, connectTime)
			if err != nil {
				return nil, NetExchangeOutput{}, err
			}
			if len(first) > 0 {
				conn = &prefixConn{Conn: tc, prefix: first}
			}
		}
	}
	stop := context.AfterFunc(ctx, func() { conn.SetDeadline(time.Now()) })
	defer stop()
	if len(send) > 0 {
		n, err := conn.Write(send)
		out.Sent = n
		if err != nil {
			// A TLS 1.3 server that rejected the client certificate may have closed the connection;
			// its alert is then the real cause.
			if in.TLS {
				if aerr := pendingTLSAlert(conn); aerr != nil {
					return nil, NetExchangeOutput{}, aerr
				}
			}
			return nil, NetExchangeOutput{}, fmt.Errorf("send: %w", err)
		}
	}
	if in.CloseWrite {
		if cw, ok := conn.(interface{ CloseWrite() error }); ok {
			cw.CloseWrite()
		}
	}

	recv, alert := receive(ctx, conn, maxBytes, idle, until, &out)
	if alert != nil {
		return nil, NetExchangeOutput{}, alert
	}
	// On Windows a reset after sending can mask the rejection alert. Any application data,
	// including the prefix read before sending, rules out this empty-response case.
	if tls13CertRequested && out.ReadError != "" && len(recv) == 0 {
		return nil, NetExchangeOutput{}, clientCertResetError(out.ReadError)
	}
	out.Truncated = len(recv) >= maxBytes
	out.ReceivedBytes = len(recv)
	out.Received, out.ReceivedEncoding = encodeData(recv, recvEnc, func() bool { return textenc.ValidTruncated(recv) })
	if out.ReceivedEncoding == "base64" {
		if err := d.screenBase64(recv); err != nil {
			return nil, NetExchangeOutput{}, err
		}
	}
	out.DurationMs = time.Since(start).Milliseconds()
	return nil, out, nil
}

// exchangeAddress checks the destination against the policy and returns where to dial.
func (d *Deps) exchangeAddress(in NetExchangeInput, host string) (network, addr string, err error) {
	if in.UnixSocket != "" {
		return "unix", in.UnixSocket, d.Policy.CheckUnixSocket(in.UnixSocket)
	}
	if in.Port <= 0 || in.Port > 65535 {
		return "", "", failure.Errorf(failure.Invalid, "port is required (1-65535) unless unix_socket")
	}
	if err := d.Policy.CheckHost(host, in.Port); err != nil {
		return "", "", err
	}
	return "tcp", net.JoinHostPort(host, strconv.Itoa(in.Port)), nil
}

// receive reads up to maxBytes bytes until until matches, idle passes without data, the peer closes
// or ctx ends. A TLS alert is a tool error. EOF sets ClosedByPeer and a timeout leaves it unset.
// Other errors preserve the data and set ReadError to the cause without the connection addresses.
func receive(ctx context.Context, conn net.Conn, maxBytes int, idle time.Duration, until *regexp.Regexp, out *NetExchangeOutput) ([]byte, error) {
	var recv []byte
	buf := make([]byte, 32<<10)
	for len(recv) < maxBytes {
		conn.SetReadDeadline(time.Now().Add(idle))
		if ctx.Err() != nil {
			break
		}
		n, err := conn.Read(buf[:min(len(buf), maxBytes-len(recv))])
		recv = append(recv, buf[:n]...)
		out.Matched = until != nil && until.Match(recv)
		if err != nil {
			switch {
			case isTLSAlert(err):
				return nil, err
			case errors.Is(err, io.EOF):
				out.ClosedByPeer = true
			case isReadTimeout(err):
				// Both the idle deadline and context cancellation interrupt the read with a timeout.
			default:
				out.ReadError = readErrorCause(err)
			}
			break
		}
		if out.Matched {
			break
		}
	}
	return recv, nil
}
