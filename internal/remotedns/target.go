package remotedns

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
)

// TargetOptions selects how processes on the target reach the bridge's resolver.
type TargetOptions struct {
	// Library is a prebuilt Linux/glibc adapter; empty compiles one on the target (Linux only).
	Library string
	// Listen is a loopback address (for example 127.0.0.1:53) for a DNS server answering A and AAAA
	// queries through the bridge. It is required where no preload adapter exists (Windows).
	Listen string
	// Configure routes the OS resolver to Listen for the life of the target (Windows: an NRPT rule and,
	// without an IPv4 default route, a loopback default route) and undoes it on Close.
	Configure bool
	// Fallback lets the preload adapter resolve a name with the target's own getaddrinfo when the bridge
	// answers that the name does not exist (Linux only; --remote-dns-fallback).
	Fallback bool
	// Require makes a Linux target that cannot prepare the preload adapter fail at startup
	// (--remote-dns-require). Without it the target continues without the adapter.
	Require bool
}

// Target owns a private per-session resolver socket and native adapter, and optionally a loopback DNS server.
type Target struct {
	Library, Socket string
	// Listen is the address of the loopback DNS server, if enabled.
	Listen string
	// Configured lists the OS resolver changes made for --remote-dns-configure.
	Configured []string
	// Fallback reports --remote-dns-fallback: the adapter retries a name the bridge does not know with
	// the target's own getaddrinfo.
	Fallback bool
	// AdapterError is why the Linux preload adapter is not in use ("" when it is, or off Linux). The
	// target then continues without it (see TargetOptions.Require).
	AdapterError string
	// Inactive is true when neither the adapter nor the loopback DNS server is in use, so remote-dns
	// does not relay anything.
	Inactive bool
	undo     func()
	dir      string
	listener net.Listener
	stub     *stub
	ctx      context.Context
	cancel   context.CancelFunc
	conn     *channel.Conn
	once     sync.Once
	mu       sync.Mutex
	closed   bool
	wg       sync.WaitGroup
	// limit bounds the lookups served at once by the preload socket and the DNS server together;
	// limited counts the refusals for the audit log.
	limit   *channel.Limiter
	limited *audit.Tally
	audit   *audit.Logger
	// trouble, when set, is told about a lookup the bridge could not answer.
	trouble atomic.Pointer[func(string)]
}

// newTarget returns a target whose refusal tally records in the audit log set by SetAudit.
func newTarget() *Target {
	t := &Target{}
	t.limited = audit.NewTally(func(count int) {
		if t.audit != nil {
			t.audit.Event("remote_dns_limit", "count", count)
		}
	})
	return t
}

// NewTarget prepares the native hook (Linux) and the optional loopback DNS server; a supplied library must
// match the target ABI.
func NewTarget(ctx context.Context, opt TargetOptions) (*Target, error) {
	t := newTarget()
	t.Fallback = opt.Fallback
	t.limit = channel.NewLimiter(t.limited.Add)
	t.ctx, t.cancel = context.WithCancel(context.Background())
	if runtime.GOOS != "linux" && opt.Fallback {
		// Only the preload adapter can fall back; the DNS server serving other targets (Windows) answers for the bridge alone.
		t.Close()
		return nil, fmt.Errorf("--remote-dns-fallback is for Linux/glibc targets, not %s", runtime.GOOS)
	}
	if runtime.GOOS != "linux" && opt.Require {
		t.Close()
		return nil, fmt.Errorf("--remote-dns-require is for Linux/glibc targets, not %s", runtime.GOOS)
	}
	if runtime.GOOS == "linux" {
		if err := t.preparePreload(ctx, opt.Library); err != nil {
			if opt.Require {
				t.Close()
				return nil, err
			}
			t.dropPreload()
			t.AdapterError = oneLine(err.Error())
			t.Inactive = opt.Listen == ""
			t.warnAdapter()
		}
	} else if opt.Listen == "" {
		t.Close()
		return nil, fmt.Errorf("--remote-dns on %s needs --remote-dns-listen 127.0.0.1:53, and --remote-dns-configure or an administrator-added resolver route to it (help_get topic windows)", runtime.GOOS)
	} else if opt.Library != "" {
		t.Close()
		return nil, fmt.Errorf("--remote-dns-library is for Linux/glibc targets; use --remote-dns-listen on %s", runtime.GOOS)
	}
	if opt.Listen != "" {
		s, err := listenStub(opt.Listen, t.ask)
		if err != nil {
			t.Close()
			return nil, err
		}
		s.limit = t.limit
		t.stub, t.Listen = s, s.addr
	}
	if opt.Configure {
		// Configure only after the server holds the address, so a second session fails before touching the OS.
		server, err := resolverAddress(t.Listen)
		if err == nil {
			t.undo, t.Configured, err = configureResolver(ctx, server, t.note)
		}
		if err != nil {
			t.Close()
			return nil, err
		}
	}
	return t, nil
}

// dropPreload discards what a failed preparePreload left behind, so the target runs without the adapter.
func (t *Target) dropPreload() {
	if t.listener != nil {
		t.listener.Close()
		t.listener = nil
	}
	if t.dir != "" {
		os.RemoveAll(t.dir)
		t.dir = ""
	}
	t.Library, t.Socket = "", ""
}

// warnAdapter reports once on standard error that the adapter is not in use. The audit log gets
// the same text from SetAudit, which runs after NewTarget.
func (t *Target) warnAdapter() {
	log.Print(t.adapterNotice())
}

// adapterNotice is the one-line explanation of a target that runs without the preload adapter.
func (t *Target) adapterNotice() string {
	if t.Inactive {
		return fmt.Sprintf("remote-dns is not active: the preload adapter is unavailable (%s) and --remote-dns-listen is not set; add --remote-dns-listen 127.0.0.1:53 and --remote-dns-configure, or --remote-dns-require to fail at startup", t.AdapterError)
	}
	return fmt.Sprintf("remote-dns runs without the preload adapter (%s); only the DNS server (--remote-dns-listen) relays lookups", t.AdapterError)
}

// Notice is the text the bridge shows in dns_status; "" when the adapter is in use (or off Linux).
func (t *Target) Notice() string {
	if t.AdapterError == "" {
		return ""
	}
	return t.adapterNotice()
}

// note records a change or a refusal to change the OS resolver on standard error and in the audit log.
func (t *Target) note(msg string) {
	log.Printf("remote-dns: %s", msg)
	if t.audit != nil {
		t.audit.Event("remote_dns_note", "message", msg)
	}
}

func (t *Target) preparePreload(ctx context.Context, library string) error {
	var err error
	t.dir, err = os.MkdirTemp("", "backscratcher-dns-")
	if err != nil {
		return err
	}
	if strings.ContainsAny(t.dir, " :\t\r\n") {
		return fmt.Errorf("remote DNS requires a temporary directory path without whitespace or colons")
	}
	t.Library, err = prepare(ctx, t.dir, library)
	if err != nil {
		return err
	}
	t.Socket = filepath.Join(t.dir, "dns.sock")
	t.listener, err = net.Listen("unix", t.Socket)
	if err == nil {
		err = os.Chmod(t.Socket, 0600)
	}
	return err
}

// ask resolves host for family ("0", "4" or "6") through the attached bridge and returns its reply
// ("OK <n> <canonical>" followed by "<family> <address>" lines, or "ERR <code>"). Each lookup is
// recorded in the audit log as remote_dns_lookup.
func (t *Target) ask(ctx context.Context, family, host string) (string, error) {
	reply, err := t.lookup(ctx, family, host)
	result, reason := lookupOutcome(reply, err)
	if t.audit != nil {
		t.audit.Event("remote_dns_lookup", "name", host, "family", familyName(family), "result", result, "reason", reason)
	}
	if f := t.trouble.Load(); f != nil && result == ResultFailed {
		(*f)(fmt.Sprintf("a lookup relayed to the bridge failed (%s)", reason))
	}
	return reply, err
}

// lookupOutcome maps the bridge's reply, or the failure to get one, to the result and fixed reason
// recorded for a lookup. The target sees only "ERR AGAIN" for a failure, so a timeout on the bridge
// is a lookup failure here.
func lookupOutcome(reply string, err error) (result, reason string) {
	var ce *channel.Error
	switch {
	case errors.As(err, &ce) && ce.Code == channel.CodeLimit:
		return ResultDenied, ReasonLimit
	case errors.As(err, &ce) && ce.Code == channel.CodeNotAllowed:
		return ResultDenied, ReasonInvalid
	case err != nil:
		return ResultFailed, ReasonFailed
	case strings.HasPrefix(reply, "OK "):
		return ResultResolved, ReasonResolved
	case strings.HasPrefix(reply, "ERR NONAME"):
		return ResultNotFound, ReasonNotFound
	case strings.HasPrefix(reply, "ERR FAMILY"):
		return ResultDenied, ReasonInvalid
	}
	return ResultFailed, ReasonFailed
}

func (t *Target) lookup(ctx context.Context, family, host string) (string, error) {
	t.mu.Lock()
	c := t.conn
	t.mu.Unlock()
	if c == nil {
		return "", errors.New("bridge not attached")
	}
	ctx, stop := context.WithTimeout(ctx, timeout)
	defer stop()
	remote, err := c.Dial(ctx, channel.KindDNS, host, 53, 0)
	if err != nil {
		if err == channel.ErrLimit {
			t.limited.Add() // the streams of the session, shared with the other features, are used up
		}
		return "", err
	}
	defer remote.Close()
	remote.SetDeadline(time.Now().Add(timeout))
	if _, err = fmt.Fprintln(remote, family); err != nil {
		return "", err
	}
	b, err := io.ReadAll(io.LimitReader(remote, 8192))
	if err != nil && len(b) == 0 {
		return "", err
	}
	return string(b), nil
}

// SetAudit records every lookup (remote_dns_lookup) and the lookups refused at the connection limit
// (remote_dns_limit, counted like proxy authentication failures) in the target's audit log.
func (t *Target) SetAudit(al *audit.Logger) {
	t.audit = al
	if t.AdapterError != "" {
		al.Event("remote_dns_adapter_unavailable", "reason", t.AdapterError, "inactive", t.Inactive)
	}
}

// SetTrouble sets the function that is told (with a short description) when a relayed lookup fails.
// It must be quick: it runs on the lookup path.
func (t *Target) SetTrouble(f func(string)) { t.trouble.Store(&f) }

func (t *Target) Register(opt *channel.Options) {
	opt.Enable(channel.RemoteDNS)
	opt.SetNotice(t.Notice())
	opt.OnAttach(func(c *channel.Conn) {
		t.mu.Lock()
		if t.closed {
			t.mu.Unlock()
			return
		}
		t.conn = c
		if t.listener != nil {
			t.wg.Add(1)
			go t.servePreload()
		}
		if t.stub != nil {
			t.stub.serve(t.ctx, &t.wg)
		}
		t.mu.Unlock()
		go func() { <-c.Done(); t.Close() }()
	})
}

// servePreload answers the preload adapter's line protocol on the private Unix socket.
func (t *Target) servePreload() {
	defer t.wg.Done()
	for {
		local, err := t.listener.Accept()
		if err != nil {
			return
		}
		release, ok := t.limit.Acquire()
		if !ok {
			local.Close()
			continue
		}
		t.wg.Add(1)
		go func() {
			defer t.wg.Done()
			defer release()
			defer local.Close()
			stopClose := context.AfterFunc(t.ctx, func() { local.Close() })
			defer stopClose()
			local.SetDeadline(time.Now().Add(timeout))
			line, err := bufio.NewReader(io.LimitReader(local, 280)).ReadString('\n')
			if err != nil {
				return
			}
			family, host, ok := strings.Cut(strings.TrimSuffix(line, "\n"), " ")
			if !ok || (family != "0" && family != "4" && family != "6") || !channel.ValidDestination(host, 53) {
				io.WriteString(local, "ERR NONAME\n")
				return
			}
			reply, err := t.ask(t.ctx, family, host)
			if err != nil {
				io.WriteString(local, "ERR AGAIN\n")
				return
			}
			io.WriteString(local, reply)
		}()
	}
}

func (t *Target) Close() {
	t.once.Do(func() {
		// Restore the OS resolver first so lookups stop reaching a server that is going away.
		if t.undo != nil {
			t.undo()
		}
		t.mu.Lock()
		t.closed = true
		if t.cancel != nil {
			t.cancel()
		}
		if t.listener != nil {
			t.listener.Close()
		}
		if t.stub != nil {
			t.stub.close()
		}
		t.mu.Unlock()
		t.wg.Wait()
		t.limited.Close()
		if t.dir != "" {
			os.RemoveAll(t.dir)
		}
	})
}

// WithNetDNSCgo returns a GODEBUG value that selects the cgo resolver: the value with ",netdns=cgo"
// appended, or "netdns=cgo" for an empty one. A value that already names netdns is returned as it is.
func WithNetDNSCgo(value string) string {
	for _, item := range strings.Split(value, ",") {
		if key, _, _ := strings.Cut(strings.TrimSpace(item), "="); key == "netdns" {
			return value
		}
	}
	if strings.TrimSpace(value) == "" {
		return "netdns=cgo"
	}
	return value + ",netdns=cgo"
}

// GoDebug sets GODEBUG=netdns=cgo in base (see WithNetDNSCgo) while the adapter is in use.
func (t *Target) GoDebug(base []string) []string {
	if t.Library == "" {
		return base
	}
	out := make([]string, 0, len(base)+1)
	value := ""
	for _, kv := range base {
		if key, v, _ := strings.Cut(kv, "="); key == "GODEBUG" {
			value = v
			continue
		}
		out = append(out, kv)
	}
	return append(out, "GODEBUG="+WithNetDNSCgo(value))
}

// Environment adds the adapter while preserving other preload libraries, and BACKSCRATCHER_DNS_FALLBACK=1
// with --remote-dns-fallback. The adapter variables always replace the caller's, so a fallback is never
// enabled without the option. Without a preload adapter (the loopback DNS server alone) the environment
// is unchanged.
func (t *Target) Environment(base []string) []string {
	if t.Library == "" {
		return base
	}
	out := make([]string, 0, len(base)+4)
	preload := t.Library
	for _, kv := range base {
		key, value, _ := strings.Cut(kv, "=")
		switch key {
		case "BACKSCRATCHER_DNS_SOCKET", "BACKSCRATCHER_DNS_LIBRARY", "BACKSCRATCHER_DNS_FALLBACK":
			continue
		case "LD_PRELOAD":
			if value != "" {
				preload += " " + value
			}
		default:
			out = append(out, kv)
		}
	}
	out = append(out, "LD_PRELOAD="+preload, "BACKSCRATCHER_DNS_SOCKET="+t.Socket, "BACKSCRATCHER_DNS_LIBRARY="+t.Library)
	if t.Fallback {
		out = append(out, "BACKSCRATCHER_DNS_FALLBACK=1")
	}
	return out
}

// oneLine folds whitespace (compiler output has newlines) and bounds the text, which also crosses the
// channel in the hello.
func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 400 {
		s = strings.ToValidUTF8(s[:400], "") + "..."
	}
	return s
}
