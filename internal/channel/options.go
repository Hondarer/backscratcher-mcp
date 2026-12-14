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
	// Meter counts the writes to the connection under the channel (see Meter). Without it, each
	// message written counts as one unit and as one step of progress.
	Meter *Meter
	// Keepalive (bridge only) is the idle time after which the bridge sends a ping; 0 disables the
	// keepalive. KeepaliveTimeout is how long it then waits for any frame before it closes the
	// session (DefaultKeepaliveTimeout when not positive).
	Keepalive        time.Duration
	KeepaliveTimeout time.Duration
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
