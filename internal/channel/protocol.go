package channel

import (
	"context"
	"errors"
	"strings"
	"time"
)

// prefix is the method prefix of channel notifications.
const prefix = "backscratcher/channel/"

// legacyPrefix identifies peers built before the channel was shared by all features.
const legacyPrefix = "backscratcher/proxy/"

const version = 2
const frameSize = 16 * 1024
const windowSize = 512 * 1024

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

// maxMessage bounds an MCP message reassembled from parts.
const maxMessage = 64 << 20
const negotiationTimeout = 30 * time.Second

// MaxStreams bounds concurrent streams per session across all features, pending opens included.
const MaxStreams = 64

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
	// target supports it, and a target that does not leaves the session usable without transfers.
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

// Frame is the payload of a channel notification.
type Frame struct {
	ID       uint64   `json:"id,omitempty"`
	Version  int      `json:"version,omitempty"`
	Features []string `json:"features,omitempty"`
	Kind     string   `json:"kind,omitempty"`
	Host     string   `json:"host,omitempty"`
	Port     int      `json:"port,omitempty"`
	Forward  uint64   `json:"forward,omitempty"`
	Bind     string   `json:"bind,omitempty"`
	Data     string   `json:"data,omitempty"`
	Bytes    int      `json:"bytes,omitempty"`
	// Received (ack) is the cumulative number of messages the sender has read from the connection
	// since the channel started, acks excluded. More (part) tells that the message continues.
	Received int64  `json:"received,omitempty"`
	More     bool   `json:"more,omitempty"`
	Error    string `json:"error,omitempty"`
	// DenyCIDRs, on an open of a local forward or SOCKS stream, are the bridge's
	// --forward-local-deny-host CIDR rules and --forward-local-deny-private ranges.
	// The target applies them to the address it actually dials, so a name that resolved
	// to a permitted address on the bridge cannot be rebound to a denied address on the
	// target. Other frames leave it empty. Peers that predate the field ignore it.
	DenyCIDRs []string `json:"deny_cidrs,omitempty"`
}
