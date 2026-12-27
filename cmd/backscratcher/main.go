// backscratcher is an MCP server that runs on a target host over stdin/stdout (typically via SSH):
//
//	ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
//
// Locally, the bridge subcommand relays to a remote backscratcher over SSH and adds direct
// local-to-remote file transfer tools:
//
//	backscratcher bridge -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
//
// Standard output carries MCP JSON-RPC only; diagnostics go to standard error and audit records to a log file.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/askpass"
	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/bridge"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/cli"
	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
	"github.com/hondarer/backscratcher-mcp/internal/routeproxy"
	"github.com/hondarer/backscratcher-mcp/internal/server"
	"github.com/hondarer/backscratcher-mcp/internal/session"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
	"github.com/hondarer/backscratcher-mcp/internal/sshpass"
	"github.com/hondarer/backscratcher-mcp/internal/transfer"
	"github.com/hondarer/backscratcher-mcp/internal/version"
)

func main() {
	log.SetOutput(os.Stderr)
	log.SetPrefix("backscratcher: ")
	log.SetFlags(0)

	// The server re-execs this binary as the watcher that ends its commands when it is killed.
	if ran, code := proc.ServeGroupWatch(); ran {
		os.Exit(code)
	}
	// The cleanup watcher re-execs this binary. It runs before askpass: the child inherits the
	// environment, and an askpass variable must not make the watcher prompt.
	if ran, code := remotedns.ServeWatch(); ran {
		os.Exit(code)
	}
	// exec_sudo re-invokes this binary as the sudo -A askpass helper.
	if ran, code := askpass.Serve(); ran {
		os.Exit(code)
	}
	// Run the silent writer before normal startup, without entering MCP server setup or its stdio transport.
	if ran, code := sessionenv.Serve(); ran {
		os.Exit(code)
	}

	// ssh starts this binary as SSH_ASKPASS (set by bridge or the ssh wrapper) to get a stored
	// login password. This runs before WrapperTool: SSH_ASKPASS may name a wrapper link (ssh).
	if ran, code := sshpass.Serve(os.Args, os.Stdout, os.Stderr); ran {
		os.Exit(code)
	}
	// Run as ssh or scp (VS Code's remote.SSH.path and the scp next to it), backscratcher stands in
	// for that client.
	if tool := sshpass.WrapperTool(os.Args[0]); tool != "" {
		os.Exit(sshpass.RunTool(tool, os.Args[1:], os.Stderr))
	}

	os.Exit(root().Run(os.Args[1:], cmdline.IO{Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}))
}

const rootUsage = `usage: backscratcher --mcp [options]     serve MCP over standard input and output (on the target)
       backscratcher --version           print the version
       backscratcher COMMAND [ARGS...]   (on the local machine; remote-dns runs on the target)

backscratcher is an MCP server that runs on a target host over standard input and output,
typically through SSH. On the local machine, its commands relay to it and use it.

Exit status: 0 success (also when the server ends on Ctrl+C, SIGTERM, or SIGHUP on Unix),
1 failure, 2 wrong usage, 4 no session or the connection was lost, 5 interrupted.
(ssh and scp return the wrapped command's exit status, or 255 on wrapper failure.)
`

// root returns the table of subcommands. Help, usage errors and exit codes follow cmdline.
// ssh, scp and connect take the arguments of the programs they stand in for, so they parse
// their own arguments.
func root() *cmdline.Group {
	return &cmdline.Group{
		Prog:  "backscratcher",
		Usage: rootUsage,
		Commands: []cmdline.Command{
			{Name: "doctor", Summary: "check a connection profile and optionally test the target connection", Run: bridge.Doctor},
			{Name: "bridge", Summary: "relay MCP to backscratcher on a target, adding file transfer and optional network tools (the agent's MCP server)", Run: bridge.Main},
			{Name: "session", Summary: "keep a bridge running for agents without MCP (start, status, stop, list, approve, logs)", Run: session.Main},
			{Name: "call", Summary: "call a tool on a running session", Run: cli.Call},
			{Name: "tools", Summary: "list the tools of a running session", Run: cli.Tools},
			{Name: "ssh-pass", Summary: "store SSH login passwords (set, delete, list, dir)", Run: sshpass.Main},
			{Name: "ssh", Summary: "run ssh with stored SSH login passwords (also as a link or copy named ssh)", Run: wrapper("ssh")},
			{Name: "scp", Summary: "run scp with stored SSH login passwords (also as a link or copy named scp)", Run: wrapper("scp")},
			{Name: "args", Summary: "encode target startup options as an --args-b64 value, or decode one (encode, decode)", Run: argsMain},
			{Name: "profile", Summary: "connection profiles for bridge, session start, and register (list, show, dir)", Run: profileMain},
			{Name: "register", Summary: "print the command or config snippet that registers the bridge in an agent (claude, codex, copilot, vscode, agy, json)", Run: registerMain},
			{Name: "connect", Summary: "OpenSSH ProxyCommand through an SSH route proxy (HTTP CONNECT)", Run: routeproxy.Main},
			{Name: "remote-dns", Summary: "remove resolver settings left by a --remote-dns-configure server that did not exit cleanly (Windows, Linux; cleanup)", Run: remotedns.Main},
			{Name: "completion", Summary: "print a shell completion script (bash, zsh, fish, powershell)", Run: cli.Completion},
			{Name: "__complete", Hidden: true, Run: cli.Complete(root)},
			{Name: "version", Summary: "print the version", Run: versionMain},
		},
		Default: serverMain,
		Options: func(w io.Writer) {
			// Defining the flags needs a parse; its result is not used.
			fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
			fs.SetOutput(io.Discard)
			_, _, _ = parseFlags(fs, []string{"--mcp"})
			fs.SetOutput(w)
			fs.PrintDefaults()
		},
	}
}

// wrapper runs ssh or scp, passing every argument through.
func wrapper(tool string) func([]string, cmdline.IO) int {
	return func(args []string, cio cmdline.IO) int { return sshpass.RunTool(tool, args, cio.Stderr) }
}

const versionUsage = `usage: backscratcher version
       backscratcher --version

Print the version.
`

func versionMain(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher version", versionUsage)
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	if len(rest) > 0 {
		return fs.Fail(cio, "unexpected argument %q", rest[0])
	}
	fmt.Fprintln(cio.Stdout, "backscratcher", version.Version)
	return cmdline.ExitOK
}

// serverMain runs the MCP server (--mcp) or prints the version (--version).
func serverMain(args []string, cio cmdline.IO) int {
	g := root()
	fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	args, err := expandArgsB64(args)
	if err != nil {
		return g.Fail(cio, "%v", err)
	}
	cfg, showVersion, err := parseFlags(fs, args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		g.PrintHelp(cio.Stdout)
		return cmdline.ExitOK
	case showVersion:
		return versionMain(nil, cio)
	case errors.Is(err, errUsage) && len(args) == 0:
		return g.Fail(cio, "give --mcp to serve MCP, or a command")
	case errors.Is(err, errUsage) && strings.HasPrefix(args[0], "-"):
		return g.Fail(cio, "--mcp is required to serve MCP")
	case errors.Is(err, errUsage):
		return g.Fail(cio, "unknown command %q", args[0])
	case err != nil:
		return g.Fail(cio, "%v", err)
	}
	if err := run(cfg); err != nil {
		log.Print(err)
		return cmdline.ExitFailure
	}
	return cmdline.ExitOK
}

// errUsage reports that backscratcher was started without --mcp.
var errUsage = errors.New("usage")

// errReadOnlyRemoved stops the startup when the removed --read-only is given.
var errReadOnlyRemoved = errors.New("--read-only was removed: the target is read-only by default; remove --read-only (use --allow-write to enable tools that change the target)")

// parseFlags builds the server configuration from the target's command line.
func parseFlags(fs *flag.FlagSet, args []string) (cfg config.Config, showVersion bool, err error) {
	cfg = config.Default()
	var (
		allowPaths, allowReadPaths, allowCommands, denyCommands, allowHosts, unsetEnv, redactPatterns, remotePorts listFlag

		dnsMode     = fs.Bool("remote-dns", false, "relay name resolution over the bridge (Linux/glibc: preload adapter when cc or --remote-dns-library is available, or --remote-dns-listen; Windows: requires --remote-dns-listen; bridge must also enable --remote-dns)")
		dnsLibrary  = fs.String("remote-dns-library", "", "path to prebuilt Linux/glibc DNS adapter (requires --remote-dns)")
		dnsListen   = fs.String("remote-dns-listen", "", "serve A/AAAA queries through the bridge on this loopback address, e.g. 127.0.0.1:53 (requires --remote-dns; required outside Linux)")
		dnsFallback = fs.Bool("remote-dns-fallback", false, "Linux: when the bridge answers that a name does not exist, resolve it with this host's own getaddrinfo (requires --remote-dns)")
		dnsRequire  = fs.Bool("remote-dns-require", false, "Linux: fail at startup when the preload adapter cannot be prepared (default: continue without it and report why in sys_get_info; requires --remote-dns)")
		dnsConfig   = fs.Bool("remote-dns-configure", false, "route the OS resolver to --remote-dns-listen on loopback port 53 and clean up on exit; requires user approval and --remote-dns. Windows: volatile NRPT rule + active-store loopback default route (administrator). Linux: rewrite /etc/resolv.conf in place (root)")
		proxyMode   = fs.Bool("permit-proxy", false, "route HTTP/HTTPS through an explicitly enabled local bridge (--proxy)")
		fwdLocal    = fs.Bool("permit-forward-local", false, "permit the bridge's local forwards and SOCKS5 to connect from this host (destinations follow --allow-host and --deny-private)")
		fwdRemote   = fs.Bool("permit-forward-remote", false, "permit the bridge's remote forwards to listen on this host's loopback")
		noCompress  = fs.Bool("no-compress", false, "refuse channel compression requested by the bridge (for a host with little CPU)")
		mcpMode     = fs.Bool("mcp", false, "serve MCP over stdin/stdout")
		finishEOF   = fs.Bool("finish-on-eof", false, "at the end of standard input, write the responses to the requests already read before exiting (default: cancel them, as on an SSH disconnect)")
		showVer     = fs.Bool("version", false, "print version and exit")
		noLog       = fs.Bool("no-log", false, "disable the audit log (overrides --log-file)")
		logFile     = fs.String("log-file", cfg.LogFile, "base path for the audit log (JSON Lines, daily files)")
		logMaxBytes = fs.Int64("log-max-bytes", cfg.LogMaxBytes, "size in bytes at which an audit log file rotates to numbered files of the same day (0 = no limit)")
		maxOut      = fs.Int("max-output", cfg.MaxOutputBytes, "maximum bytes per output stream (at least 1024)")
		maxJobs     = fs.Int("max-jobs", cfg.MaxJobs, "maximum number of running background jobs, including pty jobs (0 = no limit)")
		maxExec     = fs.Int("max-exec", cfg.MaxExec, "maximum number of exec_run and exec_sudo calls running at once (0 = no limit)")
		timeout     = fs.Duration("timeout", cfg.DefaultTimeout, "default command timeout")
		maxTime     = fs.Duration("max-timeout", cfg.MaxTimeout, "upper limit of every time argument of the tools (>= --timeout); a larger request is an error")
		initShell   = fs.String("init-shell", "", "shell that runs --init-command: "+proc.ShellsDescription()+" (default: the default shell; requires --init-command)")
		initCommand = fs.String("init-command", "", "setup command line run once in the background after the MCP connection is established; the environment it changes is applied to exec_run and job_start like env_init")
		initTimeout = fs.Duration("init-timeout", 0, "time limit of --init-command (must be positive; default: --timeout; at most --max-timeout; requires --init-command)")
		winShell    = fs.String("windows-shell", cfg.WindowsShell, "default Windows shell: "+proc.JoinShells(proc.WindowsShells()))

		toolSel        = fs.String("tools", "all", "tools to expose: comma-separated all, readonly, destructive, groups (files, search, exec, net, admin), or names, applied left to right; -name excludes and +name adds (e.g. all,-admin,-exec_sudo)")
		allowWrite     = fs.Bool("allow-write", false, "expose the tools that change the target and allow write transfers (default: read-only; net_request_http/net_exchange are limited to read-only use)")
		denyPrivate    = fs.Bool("deny-private", false, "refuse connections to loopback, link-local, private and unspecified addresses, including an address a permitted host name resolves to")
		denyUnresolved = fs.Bool("deny-unresolved", false, "refuse net_request_http through a proxy when the destination name cannot be resolved locally, if --deny-private is set")
		confirm        = fs.String("confirm", "", "tools requiring user confirmation (MCP elicitation) per call: same selector syntax as --tools (e.g. destructive or exec,fs_remove)")
		redact         = fs.Bool("redact", false, "replace secrets (private keys, tokens, passwords) in tool output with [REDACTED]")
	)
	fs.Var(&remotePorts, "forward-remote-allow-port", "limit the ports remote forwards listen on to PORT or PORT-PORT (comma-separated or repeatable; requires --permit-forward-remote)")
	fs.Var(&allowPaths, "allow-path", "restrict file read/write access to this directory (repeatable)")
	fs.Var(&allowReadPaths, "allow-read-path", "allow read-only file access under this directory (repeatable; without --allow-path, all writes are denied)")
	fs.Var(&allowCommands, "allow-command", "allow only matching program names (comma-separated globs or repeatable); shell commands require the shell itself")
	fs.Var(&denyCommands, "deny-command", "reject command lines matching this regular expression (repeatable)")
	fs.Var(&allowHosts, "allow-host", "restrict network tools to matching destinations: host glob or CIDR with optional :port, or unix:/path glob (comma-separated or repeatable)")
	fs.Var(&unsetEnv, "unset-env", "exclude matching environment variables from child processes (comma-separated globs or repeatable)")
	fs.Var(&redactPatterns, "redact-pattern", "redact output matching this regular expression with [REDACTED] (repeatable; works without --redact)")
	// serverMain expands --args-b64 before parsing, so the flag only documents it.
	fs.Func(argsB64, "options as a JSON array of strings in Base64 (standard or URL-safe, padding optional), expanded in its place (repeatable; encode with 'backscratcher args encode')", func(string) error {
		return errors.New("--args-b64 must be expanded before the options are parsed")
	})
	if err := fs.Parse(args); err != nil {
		// --read-only was removed: say what to do instead of "flag provided but not defined".
		if err.Error() == "flag provided but not defined: -read-only" {
			return cfg, false, errReadOnlyRemoved
		}
		return cfg, false, err
	}
	if *showVer {
		return cfg, true, nil
	}
	if !*mcpMode {
		return cfg, false, errUsage
	}
	// The flag package stops at the first non-flag argument, so every option after it would be ignored
	// silently, including restrictions such as --allow-path or --deny-command.
	if fs.NArg() > 0 {
		return cfg, false, fmt.Errorf("unexpected argument %q: boolean options take no value, and the options after it would be ignored", fs.Arg(0))
	}

	cfg.PermitProxy = *proxyMode
	cfg.RemoteDNS, cfg.RemoteDNSLibrary, cfg.RemoteDNSListen = *dnsMode, *dnsLibrary, *dnsListen
	if *dnsLibrary != "" && !*dnsMode {
		return cfg, false, errors.New("--remote-dns-library requires --remote-dns")
	}
	if *dnsListen != "" && !*dnsMode {
		return cfg, false, errors.New("--remote-dns-listen requires --remote-dns")
	}
	cfg.RemoteDNSFallback = *dnsFallback
	if *dnsFallback && !*dnsMode {
		return cfg, false, errors.New("--remote-dns-fallback requires --remote-dns")
	}
	cfg.RemoteDNSRequire = *dnsRequire
	if *dnsRequire && !*dnsMode {
		return cfg, false, errors.New("--remote-dns-require requires --remote-dns")
	}
	cfg.RemoteDNSConfigure = *dnsConfig
	if *dnsConfig && *dnsListen == "" {
		return cfg, false, errors.New("--remote-dns-configure requires --remote-dns and --remote-dns-listen")
	}
	cfg.PermitForwardLocal = *fwdLocal
	cfg.PermitForwardRemote = *fwdRemote
	cfg.NoCompress = *noCompress
	ports, err := policy.ParsePorts(remotePorts)
	if err != nil {
		return cfg, false, err
	}
	cfg.ForwardRemoteAllowPorts = ports
	cfg.FinishOnEOF = *finishEOF
	cfg.LogFile = *logFile
	cfg.LogMaxBytes = *logMaxBytes
	if *noLog {
		cfg.LogFile = ""
	}
	cfg.MaxOutputBytes = *maxOut
	cfg.MaxJobs = *maxJobs
	cfg.MaxExec = *maxExec
	cfg.DefaultTimeout = *timeout
	cfg.MaxTimeout = *maxTime
	cfg.WindowsShell = *winShell
	cfg.InitShell, cfg.InitCommand, cfg.InitTimeout = *initShell, *initCommand, *initTimeout
	var initTimeoutSet bool
	fs.Visit(func(f *flag.Flag) { initTimeoutSet = initTimeoutSet || f.Name == "init-timeout" })
	if initTimeoutSet && *initTimeout <= 0 {
		return cfg, false, fmt.Errorf("--init-timeout must be positive: %s", *initTimeout)
	}
	cfg.Policy = policy.Options{
		Tools:          *toolSel,
		ReadOnly:       !*allowWrite,
		Confirm:        *confirm,
		AllowPaths:     allowPaths,
		AllowReadPaths: allowReadPaths,
		AllowCommands:  splitList(allowCommands),
		DenyCommands:   denyCommands,
		AllowHosts:     splitList(allowHosts),
		DenyPrivate:    *denyPrivate,
		DenyUnresolved: *denyUnresolved,
		UnsetEnv:       splitList(unsetEnv),
		Redact:         *redact,
		RedactPatterns: redactPatterns,
	}
	return cfg, false, cfg.Validate()
}

// killChildrenOnExit is replaceable so a test can make the Job Object setup fail on any OS.
var killChildrenOnExit = proc.KillChildrenOnExit

// run serves MCP until standard input closes or a termination signal arrives. If the Job Object
// setup fails (Windows), it only logs a warning and keeps starting: descendants of commands may then
// outlive backscratcher when it is killed.
func run(cfg config.Config) error {
	if err := killChildrenOnExit(); err != nil {
		log.Printf("warning: commands may outlive backscratcher if it is killed: %v", err)
	}
	al, err := audit.OpenMax(cfg.LogFile, cfg.LogMaxBytes)
	if err != nil {
		return fmt.Errorf("open audit log: %w", err)
	}
	defer al.Close()

	// A hangup (the terminal of the session went away) ends the server like SIGTERM, so the cleanup
	// below runs. A write to standard output or error after sshd has gone fails instead of killing
	// the process with SIGPIPE, for the same reason.
	ignoreBrokenPipe()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	// The channel transport passes ordinary MCP through and answers a bridge's channel preamble,
	// so a bridge asking for features this host does not permit fails with a precise error.
	var channelOptions channel.Options
	sess := server.Session{Audit: al, WatchGroups: true}
	if cfg.RemoteDNS {
		target, err := remotedns.NewTarget(ctx, remotedns.TargetOptions{Library: cfg.RemoteDNSLibrary, Listen: cfg.RemoteDNSListen, Configure: cfg.RemoteDNSConfigure, Fallback: cfg.RemoteDNSFallback, Require: cfg.RemoteDNSRequire})
		if err != nil {
			return err
		}
		defer target.Close()
		sess.DNS = target
		target.SetAudit(al)
		target.Register(&channelOptions)
	}
	if cfg.PermitProxy {
		target, err := clientproxy.NewTarget()
		if err != nil {
			return err
		}
		defer target.Close()
		sess.Proxy = target
		target.SetAudit(al)
		target.Register(&channelOptions)
	}
	// One policy serves the tools and port forwarding, so both see the proxy secret.
	if sess.Policy, err = server.NewPolicy(cfg, sess.Proxy, al); err != nil {
		return err
	}
	if cfg.PermitForwardLocal || cfg.PermitForwardRemote {
		sess.Forward = forward.NewTarget(forward.TargetOptions{
			Local: cfg.PermitForwardLocal, Remote: cfg.PermitForwardRemote, RemotePorts: cfg.ForwardRemoteAllowPorts, Policy: sess.Policy, Audit: al,
		})
		defer sess.Forward.Close()
		sess.Forward.Register(&channelOptions)
	}
	// File transfers of a bridge always ride on the channel, and are always permitted (subject to the
	// policy), so that a bridge can negotiate them; a plain MCP connection never needs the channel.
	sess.Transfer = transfer.NewTarget(transfer.TargetOptions{Policy: sess.Policy, Audit: al})
	sess.Transfer.Register(&channelOptions)
	// Standard output is metered, so that the channel shares it between MCP and streams by bytes.
	channelOptions.Meter = new(channel.Meter)
	channelOptions.NoCompress = cfg.NoCompress
	stdout := nopCloser{channelOptions.Meter.Wrap(os.Stdout)}
	raw := &mcp.IOTransport{Reader: os.Stdin, Writer: stdout}
	// TrackRequests is above Target, so it counts the requests of plain MCP and of a channel alike.
	stdio := channel.TrackRequests(channel.Target(raw, channelOptions), channel.EOFOptions{Finish: cfg.FinishOnEOF})
	transport := stdio
	s, closeServer := server.New(cfg, sess)
	defer closeServer()

	al.Event("server_start", append([]any{"version", version.Version}, audit.ProcessAttrs()...)...)
	// Run returns when stdin closes (e.g., on SSH disconnect).
	err = s.Run(ctx, transport)
	if ctx.Err() != nil {
		err = nil
	}
	if n := stdio.Unanswered(); n > 0 && err == nil {
		err = fmt.Errorf("standard input closed with %d request(s) unanswered; the client must keep standard input open until it reads the responses (or start backscratcher with --finish-on-eof)", n)
	}
	al.Event("server_stop", "error", fmt.Sprint(err))
	return err
}

// nopCloser is a writer whose Close does nothing: closing the MCP connection leaves standard
// output open, as the SDK's StdioTransport does.
type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

// listFlag collects repeatable flag values.
type listFlag []string

func (l *listFlag) String() string { return strings.Join(*l, ",") }
func (l *listFlag) Set(v string) error {
	*l = append(*l, v)
	return nil
}

func splitList(l []string) []string {
	var out []string
	for _, v := range l {
		for f := range strings.SplitSeq(v, ",") {
			if f = strings.TrimSpace(f); f != "" {
				out = append(out, f)
			}
		}
	}
	return out
}
