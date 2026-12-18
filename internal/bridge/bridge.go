// Package bridge implements a local MCP server that relays to a remote backscratcher over SSH.
//
// It forwards all remote tools, resources, progress notifications, cancellations,
// elicitations, and log messages, and adds transfer_push and transfer_pull to copy
// files and directories directly between the local machine and the target without
// passing file contents through the agent's context.
package bridge

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/profile"
	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
	"github.com/hondarer/backscratcher-mcp/internal/sshpass"
	"github.com/hondarer/backscratcher-mcp/internal/version"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

const usage = `usage: backscratcher bridge [options] -- COMMAND [ARGS...]
       backscratcher bridge --profile NAME [options] [-- COMMAND [ARGS...]]

Run locally as the MCP server registered in the agent. COMMAND starts backscratcher
on the remote host, for example:

  backscratcher bridge -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp

All remote tools are passed through. transfer_push and transfer_pull copy files and
directories directly between this machine and the remote host without passing their
contents through the agent's context. --forward-* options forward TCP ports over the same
session; the target must permit them with --permit-forward-local or --permit-forward-remote.
--proxy routes target HTTP/HTTPS traffic through this machine (requires --permit-proxy on the
target), and --remote-dns resolves target name lookups here (requires --remote-dns on the
target).

--reconnect starts COMMAND again when the connection is lost after it was established (calls fail with
"target disconnected; reconnecting" meanwhile). The operations handled on this machine are recorded in a
local audit log (--log-file, --no-log).

Channel frames (MCP messages and stream data) are compressed with zstd when the target supports
it (--compress off|fastest|default|better; the target may refuse with --no-compress). Each
negotiation prints one result line to standard error, and backscratcher session status reports
it as "compression".

--profile NAME reads the profile NAME (see backscratcher profile list). The options of the
profile come first and those of the command line after them: an option that takes one value
uses the command line's, a repeatable option uses both, and boolean flags set in a profile
cannot be cleared on the command line. COMMAND after -- replaces the command of the profile
(and then its target options are not used). Without --profile, COMMAND is required.

Exit status: 0 when standard input ends or on Ctrl+C or SIGTERM, 1 on a failure, 2 on wrong
usage, 4 when the connection to the remote backscratcher is lost.
`

// Options configures the bridge.
type Options struct {
	RemoteDNS             bool
	Proxy                 bool
	ProxyAllowHosts       []string
	ProxyDenyHosts        []string
	ProxyAllowRuleUpdates bool
	// ProxyDenyPrivate refuses proxy connections to loopback, link-local, private, and
	// unspecified addresses (--proxy-deny-private). It stays in force after proxy_rules_update.
	ProxyDenyPrivate bool
	// ProxyDenyUnresolved refuses a proxy destination whose name cannot be resolved locally
	// when a deny range is set and the request goes through an upstream proxy
	// (--proxy-deny-unresolved). It stays in force after proxy_rules_update.
	ProxyDenyUnresolved bool
	// ProxyIdleTimeout is --proxy-idle-timeout. The zero value means the default
	// (clientproxy.DefaultIdleTimeout, 5 minutes) unless ProxyNoIdleTimeout is set,
	// which is what --proxy-idle-timeout 0 records. A positive value below 1s, or a
	// negative value, is a usage error. Setting either field requires --proxy.
	ProxyIdleTimeout time.Duration
	// ProxyNoIdleTimeout disables the client-proxy idle limit (--proxy-idle-timeout 0).
	ProxyNoIdleTimeout bool
	// Forwards are persistent forwards; ForwardAllowLocal and ForwardAllowRemote bound forward_open and SOCKS.
	Forwards                []forward.Spec
	ForwardLocalAllowHosts  []string
	ForwardRemoteAllowHosts []string
	ForwardLocalDenyHosts   []string
	ForwardRemoteDenyHosts  []string
	// ForwardLocalDenyPrivate refuses local forwards and SOCKS to loopback, link-local, private,
	// and unspecified addresses, on this machine and again on the target (--forward-local-deny-private).
	ForwardLocalDenyPrivate bool
	// RemoteDNSAllowHosts and RemoteDNSDenyHosts bound names resolved for the target.
	// Empty allows every name. Both require RemoteDNS.
	RemoteDNSAllowHosts []string
	RemoteDNSDenyHosts  []string
	// Command starts backscratcher on the target.
	Command []string
	// TransferAllowPaths restricts local read/write access to these directories (empty means unrestricted).
	TransferAllowPaths []string
	// TransferAllowReadPaths allows read-only local access under these directories.
	TransferAllowReadPaths []string
	// NoTransfer disables the transfer_push and transfer_pull tools.
	NoTransfer bool
	// Keepalive is the idle time after which the bridge pings the target over the channel; 0
	// disables it. KeepaliveTimeout is how long it then waits for any frame before it ends the
	// session; 0 stands for channel.DefaultKeepaliveTimeout. Neither applies to a bridge that needs
	// no channel (--no-transfer without other features).
	Keepalive        time.Duration
	KeepaliveTimeout time.Duration
	// Compress is --compress: the level of channel frame compression to ask the target for
	// ("fastest", "default" or "better"); "off" or the zero value asks for none. The flag defaults
	// to "default".
	Compress string
	// keepaliveTimeoutZero is set when --keepalive-timeout 0 was given on the command line.
	keepaliveTimeoutZero bool

	// Reconnect (--reconnect) starts COMMAND again when the connection to the target is lost after it
	// was established, for up to ReconnectTimeout (--reconnect-timeout, 5 minutes) from the first loss.
	Reconnect        bool
	ReconnectTimeout time.Duration
	// Redial returns the transport of a new connection when reconnecting. When nil, Command(Options.Command)
	// is started again, without a controlling terminal so that no password is asked for there.
	Redial func() mcp.Transport
	// reconnectTimeoutSet is set when --reconnect-timeout was given on the command line.
	reconnectTimeoutSet bool

	// LogFile (--log-file), LogMaxBytes (--log-max-bytes) and NoLog (--no-log) configure the local audit
	// log that OpenAudit opens. The bridge itself records to Audit only; a nil Audit records nothing.
	LogFile     string
	LogMaxBytes int64
	NoLog       bool
	Audit       *audit.Logger
}

// durationFlag is a duration flag that tells whether it was given a zero value.
type durationFlag struct {
	d    *time.Duration
	zero *bool
}

func (f *durationFlag) String() string {
	if f == nil || f.d == nil {
		return "0s"
	}
	return f.d.String()
}

func (f *durationFlag) Set(v string) error {
	d, err := time.ParseDuration(v)
	if err != nil {
		return err
	}
	*f.d, *f.zero = d, d == 0
	return nil
}

// proxyIdleFlag is --proxy-idle-timeout. An unset flag leaves the duration 0, which
// newGateway reads as the default; an explicit 0 sets disabled.
type proxyIdleFlag struct {
	d        *time.Duration
	disabled *bool
}

func (f *proxyIdleFlag) String() string {
	// A zero Value (nil fields) must not look like the default, or PrintDefaults
	// hides "(default 5m0s)".
	if f == nil || f.d == nil {
		return "0s"
	}
	if f.disabled != nil && *f.disabled {
		return "0s"
	}
	if *f.d == 0 {
		return clientproxy.DefaultIdleTimeout.String()
	}
	return f.d.String()
}

func (f *proxyIdleFlag) Set(v string) error {
	d, err := time.ParseDuration(v)
	if err != nil {
		return err
	}
	if err = checkProxyIdleDuration(d); err != nil {
		return err
	}
	if d == 0 {
		*f.d = 0
		*f.disabled = true
		return nil
	}
	*f.d = d
	*f.disabled = false
	return nil
}

func checkProxyIdleDuration(d time.Duration) error {
	if d < 0 || (d > 0 && d < time.Second) {
		return errors.New("--proxy-idle-timeout must be at least 1s, or 0 to disable")
	}
	return nil
}

func (opt Options) proxyIdleSpecified() bool {
	return opt.ProxyNoIdleTimeout || opt.ProxyIdleTimeout != 0
}

// resolvedProxyIdle returns the timeout to configure and whether it is disabled.
// The zero value selects the default unless ProxyNoIdleTimeout is set.
func (opt Options) resolvedProxyIdle() (time.Duration, bool, error) {
	if err := checkProxyIdleDuration(opt.ProxyIdleTimeout); err != nil {
		return 0, false, err
	}
	if opt.ProxyNoIdleTimeout {
		return 0, true, nil
	}
	if opt.ProxyIdleTimeout == 0 {
		return clientproxy.DefaultIdleTimeout, false, nil
	}
	return opt.ProxyIdleTimeout, false, nil
}

// CheckCompress reports an invalid --compress.
func (opt *Options) CheckCompress() error {
	switch opt.Compress {
	case "", "off", channel.CompressFastest, channel.CompressDefault, channel.CompressBetter:
		return nil
	}
	return errors.New("--compress must be off, fastest, default or better")
}

// compressLevel returns the level the channel is asked for ("" for none).
func (opt Options) compressLevel() string {
	if opt.Compress == "off" {
		return ""
	}
	return opt.Compress
}

// CheckKeepalive reports an invalid --keepalive or --keepalive-timeout.
func (opt *Options) CheckKeepalive() error {
	switch {
	case opt.Keepalive < 0:
		return errors.New("--keepalive must not be negative")
	case opt.KeepaliveTimeout < 0:
		return errors.New("--keepalive-timeout must not be negative")
	case opt.Keepalive > 0 && opt.keepaliveTimeoutZero:
		return errors.New("--keepalive-timeout must be positive when --keepalive is enabled")
	}
	return nil
}

// AddFlags registers the bridge options on fs; backscratcher session start shares them.
func (opt *Options) AddFlags(fs *flag.FlagSet) {
	fs.BoolVar(&opt.RemoteDNS, "remote-dns", false, "resolve target name lookups on this machine (requires --remote-dns on target)")
	fs.BoolVar(&opt.Proxy, "proxy", false, "enable target HTTP/HTTPS proxy over this session (requires --proxy-allow-host and --permit-proxy on target)")
	// rules appends the destination rules of an option after checking them, so that a wrong rule is a
	// usage error.
	rules := func(option string, to *[]string) func(string) error {
		return func(v string) error {
			if _, err := policy.ParseHostRules("--"+option, []string{v}, false); err != nil {
				return err
			}
			*to = append(*to, v)
			return nil
		}
	}
	const ruleHelp = "host glob or CIDR with optional :port (comma-separated or repeatable"
	fs.Func("remote-dns-allow-host", "allow names resolved for the target: "+ruleHelp+"; requires --remote-dns)", rules("remote-dns-allow-host", &opt.RemoteDNSAllowHosts))
	fs.Func("remote-dns-deny-host", "deny names resolved for the target: "+ruleHelp+"; overrides allow rules; requires --remote-dns)", rules("remote-dns-deny-host", &opt.RemoteDNSDenyHosts))
	fs.Func("proxy-allow-host", "allow proxy destinations: "+ruleHelp+"; required with and requires --proxy)", rules("proxy-allow-host", &opt.ProxyAllowHosts))
	fs.Func("proxy-deny-host", "deny proxy destinations: "+ruleHelp+"; overrides allow rules; requires --proxy)", rules("proxy-deny-host", &opt.ProxyDenyHosts))
	fs.BoolVar(&opt.ProxyDenyPrivate, "proxy-deny-private", false, "refuse proxy connections to loopback, link-local, private and unspecified addresses, including an address a permitted host name resolves to (requires --proxy; stays in force after proxy_rules_update)")
	fs.BoolVar(&opt.ProxyDenyUnresolved, "proxy-deny-unresolved", false, "refuse a proxy destination whose name cannot be resolved locally when a deny range is set and the request goes through an upstream proxy (requires --proxy; stays in force after proxy_rules_update)")
	fs.BoolVar(&opt.ProxyAllowRuleUpdates, "proxy-allow-rule-updates", false, "expose proxy_rules_update for session-local destination rule changes over MCP (requires --proxy)")
	fs.Var(&proxyIdleFlag{d: &opt.ProxyIdleTimeout, disabled: &opt.ProxyNoIdleTimeout}, "proxy-idle-timeout", "idle timeout for client proxy CONNECT tunnels and plain HTTP bodies; closed on both ends (at least 1s, or 0 to disable; requires --proxy)")
	spec := func(direction string) func(string) error {
		return func(v string) error {
			s, err := forward.ParseSpec(direction, v)
			opt.Forwards = append(opt.Forwards, s)
			return err
		}
	}
	fs.Func("forward-local", "listen on this machine and connect from the target: [BIND:]PORT:HOST:HOSTPORT, BIND 127.0.0.1 or [::1] (repeatable)", spec(forward.Local))
	fs.Func("forward-remote", "listen on the target and connect from this machine: [BIND:]PORT:HOST:HOSTPORT, BIND 127.0.0.1 or [::1] (repeatable)", spec(forward.Remote))
	fs.Func("forward-socks", "serve SOCKS5 on this machine, connecting from the target: [BIND:]PORT, BIND 127.0.0.1 or [::1] (repeatable; requires --forward-local-allow-host)", spec(forward.SOCKS))
	fs.Func("forward-local-allow-host", "allow forward_open local forwards and SOCKS destinations: "+ruleHelp+")", rules("forward-local-allow-host", &opt.ForwardLocalAllowHosts))
	fs.Func("forward-remote-allow-host", "allow forward_open remote forwards to these destinations: "+ruleHelp+")", rules("forward-remote-allow-host", &opt.ForwardRemoteAllowHosts))
	fs.Func("forward-local-deny-host", "deny forward_open local forwards and SOCKS destinations: "+ruleHelp+"; overrides allow rules)", rules("forward-local-deny-host", &opt.ForwardLocalDenyHosts))
	fs.BoolVar(&opt.ForwardLocalDenyPrivate, "forward-local-deny-private", false, "refuse local forwards and SOCKS to loopback, link-local, private and unspecified addresses, including an address the target resolves")
	fs.Func("forward-remote-deny-host", "deny forward_open remote forwards to these destinations: "+ruleHelp+"; overrides allow rules)", rules("forward-remote-deny-host", &opt.ForwardRemoteDenyHosts))
	fs.Func("transfer-allow-path", "restrict local file transfers (read/write) to this directory (repeatable)", func(v string) error {
		opt.TransferAllowPaths = append(opt.TransferAllowPaths, v)
		return nil
	})
	fs.Func("transfer-allow-read-path", "allow transfer_push to read (not transfer_pull to write) under this local directory (repeatable; without --transfer-allow-path, local writes are denied)", func(v string) error {
		opt.TransferAllowReadPaths = append(opt.TransferAllowReadPaths, v)
		return nil
	})
	fs.BoolVar(&opt.NoTransfer, "no-transfer", false, "disable transfer_push and transfer_pull")
	fs.DurationVar(&opt.Keepalive, "keepalive", channel.DefaultKeepalive, "send a channel ping after this idle time (0 disables the keepalive)")
	opt.KeepaliveTimeout = channel.DefaultKeepaliveTimeout
	fs.Var(&durationFlag{d: &opt.KeepaliveTimeout, zero: &opt.keepaliveTimeoutZero}, "keepalive-timeout", "close the session when no frame arrives within this time after a keepalive ping (must be positive when --keepalive is enabled)")
	opt.Compress = channel.CompressDefault
	fs.StringVar(&opt.Compress, "compress", channel.CompressDefault, "compress the channel frames (MCP messages and stream data) with zstd at this level: off, fastest, default or better; the target may refuse, and an older target does not compress")
	fs.BoolVar(&opt.Reconnect, "reconnect", false, "start COMMAND again when the connection to the target is lost after it was established (calls fail with \"target disconnected; reconnecting\" meanwhile; jobs on the target do not survive)")
	opt.ReconnectTimeout = DefaultReconnectTimeout
	fs.Func("reconnect-timeout", fmt.Sprintf("give up reconnecting this long after the connection was lost and exit with status 4 (default %s; requires --reconnect)", DefaultReconnectTimeout), func(v string) error {
		d, err := time.ParseDuration(v)
		if err == nil && d <= 0 {
			err = errors.New("must be positive")
		}
		opt.ReconnectTimeout, opt.reconnectTimeoutSet = d, err == nil
		return err
	})
	fs.StringVar(&opt.LogFile, "log-file", "", "base path for the local audit log (JSON Lines, daily files; default: "+audit.DefaultLocalFile()+")")
	fs.Int64Var(&opt.LogMaxBytes, "log-max-bytes", audit.DefaultMaxBytes, "size in bytes at which a local audit log file rotates to numbered files of the same day (0 = no limit)")
	fs.BoolVar(&opt.NoLog, "no-log", false, "disable the local audit log (overrides --log-file)")
}

// DefaultReconnectTimeout is the default of --reconnect-timeout.
const DefaultReconnectTimeout = 5 * time.Minute

// CheckReconnect reports an invalid --reconnect-timeout or --log-max-bytes. The timeout has to be given
// explicitly with --reconnect.
func (opt *Options) CheckReconnect() error {
	switch {
	case !opt.Reconnect && opt.reconnectTimeoutSet:
		return errors.New("--reconnect-timeout requires --reconnect")
	case opt.LogMaxBytes < 0:
		return errors.New("--log-max-bytes must not be negative")
	}
	return nil
}

// ErrDisconnected reports that the remote backscratcher went away.
var ErrDisconnected = errors.New("remote backscratcher disconnected")

// Main runs backscratcher bridge and returns the exit code. help, -h and --help ask for help only
// before COMMAND (and before --).
func Main(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher bridge", usage)
	var opt Options
	opt.AddFlags(fs.FlagSet)
	fs.String("profile", "", "connection profile NAME; its options and COMMAND are used (expanded before the options are parsed)")
	args, err := profile.Expand(args)
	if err != nil {
		return fs.Fail(cio, "%v", err)
	}
	command, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	if len(command) == 0 {
		return fs.Fail(cio, "COMMAND is required")
	}
	opt.Command = command
	if err := opt.CheckKeepalive(); err != nil {
		return fs.Fail(cio, "%v", err)
	}
	if err := opt.CheckCompress(); err != nil {
		return fs.Fail(cio, "%v", err)
	}
	if err := opt.CheckReconnect(); err != nil {
		return fs.Fail(cio, "%v", err)
	}
	if opt.Audit, err = OpenAudit(opt, "", func(msg string) { fmt.Fprintln(cio.Stderr, msg) }); err != nil {
		fmt.Fprintf(cio.Stderr, "backscratcher: %v\n", err)
		return cmdline.ExitFailure
	}
	defer opt.Audit.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err = Run(ctx, opt, Command(opt.Command), &mcp.StdioTransport{})
	switch {
	case ctx.Err() != nil || err == nil:
		// Ctrl+C or SIGTERM stops the bridge as an MCP client stops its server: a normal end.
		return cmdline.ExitOK
	case errors.Is(err, ErrDisconnected):
		fmt.Fprintf(cio.Stderr, "backscratcher: %v\n", err)
		return cmdline.ExitNoSession
	}
	fmt.Fprintf(cio.Stderr, "backscratcher: %v\n", err)
	return cmdline.ExitFailure
}

// Command returns the transport that runs command to start backscratcher on the target. The
// command's standard error goes to this process's standard error.
func Command(command []string) mcp.Transport { return commandTransport(command, false) }

// commandTransport is Command; detached starts the command without a controlling terminal (see
// sshpass.Detach), so that ssh cannot ask for a password there. A reconnect uses it: no one is
// waiting at the terminal then.
func commandTransport(command []string, detached bool) mcp.Transport {
	cmd := proc.Local(context.Background(), command[0], command[1:]...)
	cmd.Stdin, cmd.Stdout = nil, nil // the MCP connection uses pipes (process.Connect)
	// Supply stored SSH login passwords (backscratcher ssh-pass) to ssh through SSH_ASKPASS. COMMAND
	// may be a script that runs ssh, so the ssh in PATH decides the mode then.
	if self, err := os.Executable(); err == nil {
		ssh := "ssh"
		if sshpass.IsSSH(command[0]) {
			ssh = command[0]
		}
		mode := sshpass.Mode(ssh)
		cmd.Env = sshpass.Env(os.Environ(), self, mode)
		if mode == sshpass.ModeLegacy && !detached {
			sshpass.Detach(cmd)
		}
	}
	cmd.Stderr = os.Stderr // forward SSH stderr to the agent's log
	if detached {
		sshpass.Detach(cmd)
	}
	return &process{cmd: cmd}
}

// process is the transport to a target started as a command: newline-delimited JSON over its
// standard input and output, as the SDK's CommandTransport, with the writes to its standard input
// counted by a channel.Meter.
type process struct {
	cmd   *exec.Cmd
	meter channel.Meter
}

// Meter returns the meter of the writes to the command.
func (p *process) Meter() *channel.Meter { return &p.meter }

// start runs the command and returns its output and its counted input.
func (p *process) start() (io.Reader, *processInput, error) {
	stdout, err := p.cmd.StdoutPipe()
	if err != nil {
		return nil, nil, err
	}
	stdin, err := p.cmd.StdinPipe()
	if err != nil {
		return nil, nil, err
	}
	if err := p.cmd.Start(); err != nil {
		return nil, nil, err
	}
	// The connection is closed by closing the command's input, not its output.
	return stdout, &processInput{Writer: p.meter.Wrap(stdin), stdin: stdin, cmd: p.cmd}, nil
}

// Connect carries plain MCP over the command (a bridge that needs no channel).
func (p *process) Connect(ctx context.Context) (mcp.Connection, error) {
	stdout, in, err := p.start()
	if err != nil {
		return nil, err
	}
	return (&mcp.IOTransport{Reader: io.NopCloser(stdout), Writer: in}).Connect(ctx)
}

// OpenStream implements channel.StreamTransport: the byte stream of the command for the channel.
func (p *process) OpenStream(context.Context) (io.ReadWriteCloser, error) {
	stdout, in, err := p.start()
	if err != nil {
		return nil, err
	}
	return &processStream{r: stdout, w: in}, nil
}

// processStream is the byte stream of a command. Closing it closes the command's input once, which
// ends and reaps the command (see processInput.Close).
type processStream struct {
	r    io.Reader
	w    *processInput
	once sync.Once
	err  error
}

func (s *processStream) Read(b []byte) (int, error)  { return s.r.Read(b) }
func (s *processStream) Write(b []byte) (int, error) { return s.w.Write(b) }
func (s *processStream) Close() error {
	s.once.Do(func() { s.err = s.w.Close() })
	return s.err
}

// terminateWait is how long closing a command's input waits for it to exit before each further
// step, as in the SDK's CommandTransport.
var terminateWait = 5 * time.Second

// processInput is the standard input of a command. Closing it ends the command as the MCP stdio
// transport asks: close the input, wait for the command to exit, then terminate it, then kill it.
type processInput struct {
	io.Writer
	stdin io.Closer
	cmd   *exec.Cmd
}

func (p *processInput) Close() error {
	if err := p.stdin.Close(); err != nil {
		return fmt.Errorf("closing stdin: %v", err)
	}
	exited := make(chan error, 1)
	go func() { exited <- p.cmd.Wait() }()
	wait := func() (error, bool) {
		select {
		case err := <-exited:
			return err, true
		case <-time.After(terminateWait):
			return nil, false
		}
	}
	if err, ok := wait(); ok {
		return err
	}
	if p.cmd.Process.Signal(syscall.SIGTERM) == nil {
		if err, ok := wait(); ok {
			return err
		}
	}
	if err := p.cmd.Process.Kill(); err != nil {
		return err
	}
	if err, ok := wait(); ok {
		return err
	}
	return errors.New("unresponsive subprocess")
}

// Run connects to remote (the target backscratcher) and serves local (the agent) until either session ends.
func Run(ctx context.Context, opt Options, remote, local mcp.Transport) error {
	r, err := Open(ctx, opt, remote, Local{})
	if err != nil {
		return err
	}
	defer r.Close()
	ss, err := r.Connect(ctx, local)
	if err != nil {
		return err
	}
	return waitSessions(ctx, ss, r.Wait)
}

// Local configures how a Relay serves its local clients.
type Local struct {
	// Confirm answers the target's requests for user confirmation (--confirm on the target).
	// When nil, the requests go to the local client: an agent's MCP client asks its user.
	//
	// When set, the relay asks Confirm instead and drops the answers that local clients attach
	// to their calls. Clients of backscratcher session are commands that the agent runs itself, so
	// an answer from them would be the agent approving its own call.
	Confirm func(ctx context.Context, params *mcp.ElicitParams) (*mcp.ElicitResult, error)
	// Reconnecting, when set, is called with true when the connection to the target is lost and
	// reconnecting starts (--reconnect), and with false when the connection is back.
	Reconnecting func(reconnecting bool)
	// Verbose, when set, receives one line for each use, refresh and drop of the kept tool list
	// (see toolscache.go).
	Verbose func(msg string)
}

// Relay holds the session with the target and the MCP server that local clients connect to.
type Relay struct {
	cs       atomic.Pointer[mcp.ClientSession] // replaced when the connection is re-established
	srv      *mcp.Server
	local    Local
	opt      Options
	forwards *forward.Manager
	cancel   context.CancelFunc
	audit    *audit.Logger // nil records nothing
	dns      *remotedns.Gateway
	xfer     *transfer // nil with --no-transfer
	started  time.Time

	mu       sync.Mutex
	sessions map[*mcp.ServerSession]bool
	routes   map[string]progressRoute
	nextID   uint64
	closed   bool
	connAt   time.Time // when the current connection was established
	lost     bool      // the end of the current connection was recorded
	lostErr  error     // why the connection ended by itself, without --reconnect

	rc *reconnector // nil without --reconnect

	// compConn is the current channel connection, for the compression status.
	compConn atomic.Pointer[channel.Conn]

	toolsMu    sync.Mutex      // guards toolsFresh and relayed; also held while the list is fetched
	toolsFresh bool            // the registered tools are the target's current list
	relayed    map[string]bool // names of the tools registered from the target's list
}

// progressRoute is the local session and progress token of a relayed call. Each relayed call
// gets a token of its own on the target, because tokens from different clients may collide.
type progressRoute struct {
	ss    *mcp.ServerSession
	token any
}

// Open connects to remote (the target backscratcher) and prepares the tools for local clients.
func Open(ctx context.Context, opt Options, remote mcp.Transport, local Local) (_ *Relay, err error) {
	if err := opt.CheckKeepalive(); err != nil {
		return nil, err
	}
	if err := opt.CheckCompress(); err != nil {
		return nil, err
	}
	if !opt.RemoteDNS && (len(opt.RemoteDNSAllowHosts) > 0 || len(opt.RemoteDNSDenyHosts) > 0) {
		return nil, errors.New("--remote-dns-allow-host and --remote-dns-deny-host require --remote-dns")
	}
	var dnsAllow, dnsDeny policy.HostRules
	if opt.RemoteDNS {
		if dnsAllow, err = policy.ParseHostRules("--remote-dns-allow-host", opt.RemoteDNSAllowHosts, false); err != nil {
			return nil, err
		}
		if dnsDeny, err = policy.ParseHostRules("--remote-dns-deny-host", opt.RemoteDNSDenyHosts, false); err != nil {
			return nil, err
		}
	}
	if err := opt.CheckReconnect(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	r := &Relay{local: local, opt: opt, cancel: cancel, audit: opt.Audit, started: time.Now(), sessions: map[*mcp.ServerSession]bool{}, routes: map[string]progressRoute{}}
	if local.Confirm != nil {
		r.local.Confirm = r.auditedConfirm(local.Confirm)
	}
	defer func() {
		if err != nil {
			r.record("connect", map[string]any{"reconnect": opt.Reconnect}, r.started, err, nil)
			r.Close()
		}
	}()

	var channelOptions channel.Options
	// Transfers always use the channel, whatever else it carries; only --no-transfer leaves a bridge
	// that needs no channel without one.
	var transferConn atomic.Pointer[channel.Conn]
	if !opt.NoTransfer {
		channelOptions.Enable(channel.FileTransfer)
		channelOptions.OnAttach(func(c *channel.Conn) { transferConn.Store(c) })
	}
	var dns *remotedns.Gateway
	if opt.RemoteDNS {
		dns = remotedns.RegisterGatewayRules(&channelOptions, dnsAllow, dnsDeny)
		r.dns = dns
	}
	gateway, err := newGateway(opt, &channelOptions)
	if err != nil {
		return nil, err
	}
	r.forwards, err = forward.NewManager(opt.Forwards, opt.ForwardLocalAllowHosts, opt.ForwardRemoteAllowHosts, opt.ForwardLocalDenyHosts, opt.ForwardRemoteDenyHosts)
	if err != nil {
		return nil, err
	}
	if opt.Reconnect {
		r.forwards.SetReconnect(r.forwardSkipped)
	}
	if opt.ForwardLocalDenyPrivate {
		// Before any listener accepts, so the ranges are on the first dial and on forward_status.
		r.forwards.PinLocalPrivateDeny()
	}
	if r.forwards.Enabled() {
		// Local listeners are bound before the target starts so that a busy port fails fast.
		if err := r.forwards.Bind(); err != nil {
			return nil, err
		}
		r.forwards.Register(&channelOptions)
	}
	channelOptions.Keepalive = opt.Keepalive
	channelOptions.KeepaliveTimeout = opt.KeepaliveTimeout
	// The totals continue across a reconnect; the line of each negotiation goes to standard error.
	channelOptions.Compress = opt.compressLevel()
	channelOptions.CompressionStats = new(channel.CompressionStats)
	channelOptions.OnAttach(func(c *channel.Conn) {
		r.compConn.Store(c)
		log.Print(compressionLine(c.Compression()))
	})
	// wrap puts the channel on a transport to the target when any feature needs one. A new connection
	// after a loss reuses the same options, so every component is attached again (see reconnector).
	wrap := func(base mcp.Transport) mcp.Transport {
		if len(channelOptions.Features) == 0 {
			return base
		}
		co := channelOptions
		if m, ok := base.(interface{ Meter() *channel.Meter }); ok {
			co.Meter = m.Meter()
		}
		return channel.Client(base, co)
	}
	remote = wrap(remote)
	localPolicy, err := policy.New(policy.Options{AllowPaths: opt.TransferAllowPaths, AllowReadPaths: opt.TransferAllowReadPaths}, nil)
	if err != nil {
		return nil, err
	}

	// Local sessions connect after the remote session; no remote notifications arrive before tool calls.
	cs, err := r.newRemoteClient().Connect(ctx, remote, nil)
	if err != nil {
		return nil, fmt.Errorf("connect to remote backscratcher: %w", err)
	}
	r.cs.Store(cs)

	init := cs.InitializeResult()
	instructions := bridgeInstructions(init, opt, gateway != nil, r.forwards, dns != nil)
	if msg := versionMismatch(version.Version, init); msg != "" {
		// The session goes on: a mismatch is usually harmless, but options and tools may differ.
		log.Print(msg)
		instructions += "\n\n" + msg + ". Tell the user about this, since tools and options may differ from what either version documents."
	}
	sopt := &mcp.ServerOptions{Instructions: instructions}
	if hasCompletions(init) {
		sopt.CompletionHandler = r.complete
	}
	r.srv = mcp.NewServer(&mcp.Implementation{Name: "backscratcher", Title: "backscratcher (bridge)", Version: remoteVersion(init)}, sopt)

	tools, err := r.relayTools(ctx, cs)
	if err != nil {
		return nil, err
	}
	r.toolsMu.Lock()
	r.toolsFetched(tools)
	r.toolsMu.Unlock()
	r.srv.AddReceivingMiddleware(r.toolsListMiddleware)
	registerProxyTools(r.srv, gateway, opt.ProxyAllowRuleUpdates, r.audit)

	if dns != nil {
		registerDNSTools(r.srv, dns)
	}
	if r.forwards.Enabled() {
		registerForwardTools(r.srv, r.forwards, r.audit)
	}
	if err := r.relayResources(ctx, cs); err != nil {
		return nil, err
	}
	if err := r.relayPrompts(ctx, cs); err != nil {
		return nil, err
	}
	setTargetLogLevel(ctx, cs)
	if !opt.NoTransfer {
		t := &transfer{local: localPolicy, audit: r.audit}
		if err := t.init(transferConn.Load()); err != nil {
			return nil, err
		}
		t.register(r.srv)
		r.xfer = t
	}
	r.recordStart(init, opt, gateway != nil)
	if opt.Reconnect {
		r.rc = newReconnector(r, opt, wrap, &transferConn, tools, remoteVersion(init))
		go r.rc.run(ctx)
	}
	return r, nil
}

// Connect serves one local client over t until the client or the relay ends.
func (r *Relay) Connect(ctx context.Context, t mcp.Transport) (*mcp.ServerSession, error) {
	ss, err := r.srv.Connect(ctx, t, nil)
	if err != nil {
		return nil, err
	}
	r.mu.Lock()
	r.sessions[ss] = true
	r.mu.Unlock()
	go func() {
		_ = ss.Wait()
		r.mu.Lock()
		delete(r.sessions, ss)
		r.mu.Unlock()
	}()
	return ss, nil
}

// Wait waits until the session with the target ends. With --reconnect that is when reconnecting
// has been given up.
func (r *Relay) Wait() error {
	if r.rc != nil {
		return r.rc.wait()
	}
	err := r.cs.Load().Wait()
	if err == nil || errors.Is(err, io.EOF) {
		err = ErrDisconnected
	}
	r.noteLost(err)
	return err
}

// compressionLine is the line the bridge writes to standard error after each negotiation.
func compressionLine(st channel.CompressionStatus) string {
	if st.Method == "zstd" {
		return "backscratcher: channel compression: zstd (level " + st.Level + ")"
	}
	return "backscratcher: channel compression: off (" + st.Reason + ")"
}

// Compression returns the state of channel compression and the byte totals since the relay
// opened. ok is false while no channel is established, or when the bridge needs none.
func (r *Relay) Compression() (st channel.CompressionStatus, ok bool) {
	c := r.compConn.Load()
	if c == nil {
		return st, false
	}
	return c.Compression(), true
}

// RemoteVersion returns the version of backscratcher on the target.
func (r *Relay) RemoteVersion() string { return remoteVersion(r.cs.Load().InitializeResult()) }

// Close ends the local sessions and the session with the target, and closes the port forwards.
func (r *Relay) Close() {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return
	}
	r.closed = true
	sessions := make([]*mcp.ServerSession, 0, len(r.sessions))
	for ss := range r.sessions {
		sessions = append(sessions, ss)
	}
	r.mu.Unlock()
	for _, ss := range sessions {
		ss.Close()
	}
	r.recordStop()
	if r.rc != nil {
		// Ends a reconnect in progress.
		r.cancel()
	}
	if cs := r.cs.Load(); cs != nil {
		cs.Close()
	}
	if r.forwards != nil {
		r.forwards.Close()
	}
	r.cancel()
}

// anySession returns a connected local session; Run has exactly one.
func (r *Relay) anySession() *mcp.ServerSession {
	r.mu.Lock()
	defer r.mu.Unlock()
	for ss := range r.sessions {
		return ss
	}
	return nil
}

// route gives a relayed call its own progress token on the target. The returned function
// removes the route when the call ends.
func (r *Relay) route(ss *mcp.ServerSession, token any) (string, func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	id := fmt.Sprintf("relay-%d", r.nextID)
	r.routes[id] = progressRoute{ss: ss, token: token}
	return id, func() {
		r.mu.Lock()
		delete(r.routes, id)
		r.mu.Unlock()
	}
}

// newGateway creates the client proxy gateway when --proxy is set and registers it on o.
func newGateway(opt Options, channelOpt *channel.Options) (*clientproxy.Gateway, error) {
	if !opt.Proxy {
		if len(opt.ProxyAllowHosts) > 0 || len(opt.ProxyDenyHosts) > 0 || opt.ProxyAllowRuleUpdates || opt.ProxyDenyPrivate || opt.ProxyDenyUnresolved || opt.proxyIdleSpecified() {
			return nil, errors.New("proxy rules, --proxy-allow-rule-updates, --proxy-deny-private, --proxy-deny-unresolved and --proxy-idle-timeout require --proxy")
		}
		return nil, nil
	}
	idle, disabled, err := opt.resolvedProxyIdle()
	if err != nil {
		return nil, err
	}
	gateway, err := clientproxy.NewGatewayWith(clientproxy.GatewayOptions{
		Allow: opt.ProxyAllowHosts, Deny: opt.ProxyDenyHosts, DenyPrivate: opt.ProxyDenyPrivate, DenyUnresolved: opt.ProxyDenyUnresolved,
		IdleTimeout: idle, NoIdleTimeout: disabled,
	})
	if err != nil {
		return nil, err
	}
	gateway.Register(channelOpt)
	return gateway, nil
}

// newRemoteClient creates the client for the target. Progress notifications go to the local
// session of the call they belong to, and log messages to every local session.
func (r *Relay) newRemoteClient() *mcp.Client {
	copt := &mcp.ClientOptions{
		ToolListChangedHandler: func(context.Context, *mcp.ToolListChangedRequest) { r.dropTools("the target sent tools/list_changed") },
		ProgressNotificationHandler: func(ctx context.Context, req *mcp.ProgressNotificationClientRequest) {
			id, _ := req.Params.ProgressToken.(string)
			r.mu.Lock()
			route, ok := r.routes[id]
			r.mu.Unlock()
			if ok {
				p := *req.Params
				p.ProgressToken = route.token
				_ = route.ss.NotifyProgress(ctx, &p)
			}
		},
		LoggingMessageHandler: func(ctx context.Context, req *mcp.LoggingMessageRequest) {
			r.mu.Lock()
			sessions := make([]*mcp.ServerSession, 0, len(r.sessions))
			for ss := range r.sessions {
				sessions = append(sessions, ss)
			}
			r.mu.Unlock()
			for _, ss := range sessions {
				_ = ss.Log(ctx, req.Params)
			}
		},
	}
	if r.local.Confirm != nil {
		// The SDK's multi-round-trip handling answers the target's input requests through
		// ElicitationHandler and retries the call itself.
		copt.ElicitationHandler = func(ctx context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			return r.local.Confirm(ctx, req.Params)
		}
		return mcp.NewClient(&mcp.Implementation{Name: wire.BridgeClientName, Version: version.Version}, copt)
	}
	// Return elicitation requests to the agent as-is and forward the retried call with answers to the target.
	copt.MultiRoundTrip = &mcp.MultiRoundTripOptions{Disabled: true}
	copt.ElicitationHandler = func(ctx context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		ss := r.anySession()
		if ss == nil {
			return nil, errors.New("agent is not connected")
		}
		return ss.Elicit(ctx, req.Params)
	}
	return mcp.NewClient(&mcp.Implementation{Name: wire.BridgeClientName, Version: version.Version}, copt)
}

// bridgeInstructions extends the target's instructions with the bridge's own tools.
func bridgeInstructions(init *mcp.InitializeResult, opt Options, proxy bool, forwards *forward.Manager, dns bool) string {
	instructions := ""
	if init != nil {
		instructions = init.Instructions
	}
	if proxy {
		instructions += "\nClient proxy enabled: use proxy_status to inspect state, destination rules, open connections, and recent connection events."
		if opt.ProxyAllowRuleUpdates {
			instructions += " Use proxy_rules_update only for user-authorized rule changes; read rules_revision from proxy_status before replacing both lists. Updates close idle plain HTTP connections and apply to new connections and later requests on open plain HTTP connections; in-flight requests and CONNECT tunnels stay open. Pinned --proxy-deny-private and --proxy-deny-unresolved restrictions cannot be removed. Changes last only for this session."
		}
	}
	if forwards.Enabled() {
		instructions += "\n" + forwardInstructions(forwards)
	}
	if dns {
		instructions += "\n" + dnsInstructions
	}
	if !opt.NoTransfer {
		instructions += "\n\n" + transferInstructions
	}
	return instructions
}

// waitSessions waits until the agent or the target session ends, then closes the agent session.
func waitSessions(ctx context.Context, ss *mcp.ServerSession, wait func() error) error {
	done := make(chan error, 2)
	go func() { done <- ss.Wait() }()
	go func() { done <- wait() }()
	err := <-done
	ss.Close()
	if errors.Is(err, io.EOF) {
		err = nil
	}
	if err != nil && ctx.Err() == nil {
		log.Printf("bridge: %v", err)
	}
	return err
}

// versionMismatch returns the notice for a target whose version differs from the bridge's, or "" when
// they are the same or the target reports none. Versions are compared as strings: which one is newer
// is not decided, and development builds ("dev") are treated the same way.
func versionMismatch(bridge string, init *mcp.InitializeResult) string {
	if init == nil || init.ServerInfo == nil || init.ServerInfo.Version == "" || init.ServerInfo.Version == bridge {
		return ""
	}
	return fmt.Sprintf("version mismatch: bridge %s, target %s; update both to the same release", bridge, init.ServerInfo.Version)
}

func remoteVersion(init *mcp.InitializeResult) string {
	if init != nil && init.ServerInfo != nil {
		return init.ServerInfo.Version
	}
	return version.Version
}

// relayTools registers the target's tools on the local server and forwards invocations. It returns
// the tools, which a reconnect compares with those of the new connection.
func (r *Relay) relayTools(ctx context.Context, cs *mcp.ClientSession) ([]*mcp.Tool, error) {
	var tools []*mcp.Tool
	for tool, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return nil, fmt.Errorf("list remote tools: %w", err)
		}
		tools = append(tools, tool)
		r.srv.AddTool(tool, r.callTool)
	}
	return tools, nil
}

// callTool forwards a call to the target.
func (r *Relay) callTool(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if r.rc != nil && r.rc.active() {
		return nil, errReconnecting
	}
	// Forward _meta and, for an agent, its answers to input requests; context cancellation propagates to the target.
	p := &mcp.CallToolParams{Meta: req.Params.Meta, Name: req.Params.Name, Arguments: req.Params.Arguments}
	if r.local.Confirm == nil {
		p.InputResponses, p.RequestState = req.Params.InputResponses, req.Params.RequestState
	}
	if token := req.Params.GetProgressToken(); token != nil {
		id, unroute := r.route(req.Session, token)
		defer unroute()
		p.Meta = maps.Clone(req.Params.Meta)
		p.SetProgressToken(id)
	}
	res, err := r.cs.Load().CallTool(ctx, p)
	if r.rc != nil {
		return r.rc.after(ctx, p, res, err)
	}
	return res, err
}

// relayResources registers and forwards the target's resources (help topics) and resource templates.
func (r *Relay) relayResources(ctx context.Context, cs *mcp.ClientSession) error {
	init := cs.InitializeResult()
	if init == nil || init.Capabilities == nil || init.Capabilities.Resources == nil {
		return nil
	}
	for res, err := range cs.Resources(ctx, nil) {
		if err != nil {
			return fmt.Errorf("list remote resources: %w", err)
		}
		r.srv.AddResource(res, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			return r.readResource(ctx, req)
		})
	}
	return r.relayResourceTemplates(ctx, cs)
}

// readResource forwards a resource read (a help topic or a file) to the target.
func (r *Relay) readResource(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	if r.rc != nil && r.rc.active() {
		return nil, errReconnecting
	}
	return r.cs.Load().ReadResource(ctx, &mcp.ReadResourceParams{Meta: req.Params.Meta, URI: req.Params.URI})
}
