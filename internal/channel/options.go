package channel

import (
	"context"
	"io"
	"slices"
	"time"
)

// Options configures one side of the channel. Features are requested on the bridge and permitted on the target.
type Options struct {
	Features []string
	// Meter counts the writes to the connection under the channel (see Meter). Without it, the
	// connection is shared by the wire size of each frame, and progress within one write is not seen.
	Meter *Meter
	// Keepalive (bridge only) is the idle time after which the bridge sends a ping; 0 disables the
	// keepalive. KeepaliveTimeout is how long it then waits for any frame before it closes the
	// session (DefaultKeepaliveTimeout when not positive).
	Keepalive        time.Duration
	KeepaliveTimeout time.Duration
	// Compress (bridge only) is the level of frame compression to ask the target for: "fastest",
	// "default" or "better". The zero value asks for none. The target uses the level the bridge
	// asked for in both directions.
	Compress string
	// NoCompress (target only) refuses compression when the bridge asks for it.
	NoCompress bool
	// CompressionStats, when set, receives the byte counts of every connection made with these
	// options, so that the totals continue across a reconnect.
	CompressionStats *CompressionStats
	// compressMin overrides the smallest payload that is compressed (tests and measurements).
	compressMin int
	// stall is how long a write may make no progress before the session is closed (default
	// writeStall; tests shorten it).
	stall time.Duration
	// inFlight overrides inFlightLimit (tests and measurements).
	inFlight int
	// TestAfterAbortStop lets tests run a competing Close after Abort stops the stream.
	TestAfterAbortStop func(io.Closer)
	// open handles peer-initiated streams by kind; each call runs in its own goroutine and must Accept or Reject.
	open map[string]func(context.Context, *Incoming)
	// report receives limit and auth_failed notices (bridge only): from the target, and the limit
	// of streams the target opens reached on the bridge.
	report []func(kind, side string, f Frame)
	ids    *ConnectionIDs
	attach []func(*Conn)
	// Listen opens a remote forward listener (target only) and returns the bound port.
	Listen func(c *Conn, forward uint64, bind string, port int) (int, error)
	// Unlisten closes a remote forward listener (target only).
	Unlisten func(forward uint64)
	// Setup runs on the bridge after hello and before ready, for example to listen persistent remote forwards.
	Setup func(ctx context.Context, c *Conn) error
	// proxyIdle is the proxy_idle value written in this side's hello.
	// 0 omits the field. -1 disables the timeout. A positive value is whole seconds.
	proxyIdle int
	// notice is the notice written in this side's hello (see Frame.Notice).
	notice string
}

// SetNotice sets the text this side tells the peer in its hello, for the peer's status tool.
func (o *Options) SetNotice(text string) { o.notice = text }

// maxProxyIdleSeconds is the largest idle timeout a time.Duration can hold, in seconds.
const maxProxyIdleSeconds = int64(^uint64(0)>>1) / int64(time.Second)

// SetProxyIdle sets the client-proxy idle timeout announced in this side's hello
// when the HTTP proxy feature is enabled. d <= 0 disables the timeout (the field
// is -1). A positive d is sent as whole seconds; a positive value below one second
// is sent as one second so it is not omitted. Leave the call out to omit the field;
// the peer then uses 5 minutes. This side may enforce d exactly; the peer sees the
// whole seconds recorded here.
func (o *Options) SetProxyIdle(d time.Duration) {
	if d <= 0 {
		o.proxyIdle = -1
		return
	}
	secs := int64(d / time.Second)
	if secs < 1 {
		secs = 1
	}
	if secs > maxProxyIdleSeconds {
		secs = maxProxyIdleSeconds
	}
	if limit := int64(^uint(0) >> 1); secs > limit {
		secs = limit
	}
	o.proxyIdle = int(secs)
}

// Enable adds a feature.
func (o *Options) Enable(feature string) {
	if !slices.Contains(o.Features, feature) {
		o.Features = append(o.Features, feature)
	}
}

// Handle registers the handler for peer-initiated streams of kind.
func (o *Options) Handle(kind string, fn func(context.Context, *Incoming)) {
	if o.open == nil {
		o.open = map[string]func(context.Context, *Incoming){}
	}
	o.open[kind] = fn
}

// OnReport adds a receiver of limit and auth_failed notices. side tells where the notice arose
// (SideTarget for a report of the target, SideBridge for the stream limit of the bridge); f carries
// the kind, destination and forward of the stream when known.
func (o *Options) OnReport(fn func(kind, side string, f Frame)) { o.report = append(o.report, fn) }

// OnAttach adds a callback run once the channel is ready.
func (o *Options) OnAttach(fn func(*Conn)) { o.attach = append(o.attach, fn) }
