package channel

import (
	"context"
	"errors"
	"strings"
	"time"
)

// version is the wire protocol version carried in the preamble and in hello.
const version = 3

// frameHeaderSize is the size of the fixed big-endian header that starts every frame.
const frameHeaderSize = 16

// frameSize is the largest payload of a data frame and of an MCP part.
const frameSize = 32 * 1024
const windowSize = 512 * 1024

// maxControlPayload bounds the JSON payload of a control frame.
const maxControlPayload = 24 * 1024

// ioBufferSize is the size of the buffered reader and writer over the byte stream.
const ioBufferSize = 64 * 1024

// inFlightLimit bounds the bytes written to the connection that the peer has not yet reported as
// received (see Conn.gated). Without it, the buffers between the writer and a slow link (the ssh
// pipe, the SSH channel, socket buffers) fill with one class of traffic and every other frame,
// window updates included, waits behind them. Options.inFlight overrides it for tests and
// measurements.
const inFlightLimit = 1024 * 1024

// ackBytes is the most received bytes the reader leaves unreported (a quarter of a smaller limit).
const ackBytes = 32 * 1024

// splitSize is the size of an MCP message above which it is sent in parts of frameSize, so that
// frames of other streams and acks go out between the parts, and a part waits for the in-flight limit
// instead of the whole message.
const splitSize = 2 * frameSize

// maxMessage bounds an MCP message, whole or reassembled from parts.
const maxMessage = 64 << 20
const negotiationTimeout = 30 * time.Second

// Stream limits per session. MaxStreams bounds all streams across features, pending opens
// included. ReservedDNSStreams of them are kept for KindDNS, so the other kinds share
// MaxNonDNSStreams; KindDNS may also use any slot they leave free. KindTransfer is further limited
// to MaxTransferStreams so that file transfers leave room for forwards.
const (
	MaxStreams         = 64
	ReservedDNSStreams = 8
	MaxNonDNSStreams   = MaxStreams - ReservedDNSStreams
	MaxTransferStreams = 16
)

// Keepalive defaults: after an idle Keepalive the bridge pings, and closes the session when nothing
// arrives within KeepaliveTimeout.
const (
	DefaultKeepalive        = 30 * time.Second
	DefaultKeepaliveTimeout = 30 * time.Second
)

// MaxForwards bounds listeners per session, persistent and tool-created alike.
const MaxForwards = 16

// Features negotiated in hello.
const (
	RemoteDNS     = "remote_dns"
	HTTPProxy     = "http_proxy"
	ForwardLocal  = "forward_local"
	ForwardRemote = "forward_remote"
	// FileTransfer lets the bridge open KindTransfer streams for transfer_push and transfer_pull. Unlike
	// the other features it is optional on the target: the hello answer tells the bridge whether the
	// target offers it. A v3 target always knows it and leaves it out only when its fs_manifest or
	// fs_read tool is disabled; the session then stays usable without transfers.
	FileTransfer = "file_transfer"
)

// Stream kinds carried by open.
const (
	KindDNS     = "dns"     // target to bridge: name resolution only
	KindHTTP    = "http"    // target to bridge: HTTP proxy request
	KindConnect = "connect" // target to bridge: HTTP proxy CONNECT
	KindForward = "forward" // bridge to target: local forward; target to bridge: remote forward
	KindSOCKS   = "socks"   // bridge to target: SOCKS5 CONNECT
	// KindTransfer is a bridge to target file transfer operation (see package transfer). The stream
	// carries the operation and its data; no host or port is given.
	KindTransfer = "transfer"
)

// Fixed failure codes in open_result and listen_result. Raw network errors never cross the channel.
const (
	CodeNotAllowed  = "not_allowed"
	CodeLimit       = "limit"
	CodeRefused     = "refused"
	CodeUnreachable = "unreachable"
	CodeNoName      = "name_not_resolved"
	CodeTimeout     = "timeout"
	CodeFailed      = "failed"
	CodeClosed      = "closed"
	CodeInUse       = "address_in_use"
	CodePermission  = "permission_denied"
	// CodeAborted in a close frame tells that the stream was cut off (for example by a TCP reset)
	// rather than ended normally. A close frame without an error ends the stream normally. Peers
	// that predate it ignore the field and treat the close as a normal end.
	CodeAborted = "aborted"
)

// Error is a failure reported with a fixed code.
type Error struct {
	Code string
	peer bool // the peer answered a Dial with it (see FromPeer)
}

func (e *Error) Error() string { return strings.ReplaceAll(e.Code, "_", " ") }

// ErrLimit is returned by Dial when this side has no stream left; the peer was not asked.
var ErrLimit = &Error{Code: CodeLimit}

// ErrAborted is returned by Read, after the data received before, and by Write on a stream that the
// peer aborted (see CodeAborted).
var ErrAborted = &Error{Code: CodeAborted}

// Code returns the fixed code of err.
func Code(err error) string {
	var ce *Error
	if errors.As(err, &ce) {
		return ce.Code
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return CodeTimeout
	}
	return CodeFailed
}

// Frame is the JSON payload of a control frame. Stream frames carry the stream ID in the header;
// only a report carries it here.
type Frame struct {
	ID       uint64   `json:"id,omitempty"`
	Version  int      `json:"version,omitempty"`
	Features []string `json:"features,omitempty"`
	// ProxyIdle, on the bridge hello, is the client-proxy idle timeout in whole
	// seconds when the HTTP proxy feature is enabled. -1 disables the timeout.
	// 0 is omitted (an older bridge); the target then uses 5 minutes. Other
	// frames leave it 0, so omitempty keeps their payloads unchanged.
	ProxyIdle int `json:"proxy_idle,omitempty"`
	// Notice, on the target hello, is the reason remote-dns does not use its preload adapter. The
	// bridge shows it in dns_status. Other frames leave it empty, so omitempty keeps their payloads
	// unchanged, and a peer that predates it ignores it.
	Notice string `json:"notice,omitempty"`
	// Compression, on a hello, asks for or answers about frame compression (see CompressionHello).
	// A peer that predates it ignores it and does not answer; other frames leave it nil.
	Compression *CompressionHello `json:"compression,omitempty"`
	Kind        string            `json:"kind,omitempty"`
	Host        string            `json:"host,omitempty"`
	Port        int               `json:"port,omitempty"`
	Forward     uint64            `json:"forward,omitempty"`
	Bind        string            `json:"bind,omitempty"`
	Report      string            `json:"report,omitempty"`
	Error       string            `json:"error,omitempty"`
	// Reason, on a successful open_result, is an audit note for the opener. A result that
	// carries Error leaves it empty, and so does every other frame. Omitempty keeps a
	// result with no note identical to a frame that has only its stream ID.
	Reason string `json:"reason,omitempty"`
	// DenyCIDRs, on an open of a local forward or SOCKS stream, are the bridge's
	// --forward-local-deny-host CIDR rules and --forward-local-deny-private ranges.
	// The target applies them to the address it actually dials, so a name that resolved
	// to a permitted address on the bridge cannot be rebound to a denied address on the
	// target. Other frames leave it empty.
	DenyCIDRs []string `json:"deny_cidrs,omitempty"`
}
