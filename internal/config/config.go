// Package config defines backscratcher's runtime settings.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// Config holds backscratcher's runtime settings.
type Config struct {
	// PermitProxy routes HTTP/HTTPS through the bridge (--permit-proxy).
	PermitProxy      bool
	RemoteDNS        bool
	RemoteDNSLibrary string
	// RemoteDNSListen is the loopback address of the DNS server answering through the bridge (--remote-dns-listen).
	RemoteDNSListen string
	// RemoteDNSConfigure routes the OS resolver to RemoteDNSListen during the session (--remote-dns-configure).
	RemoteDNSConfigure bool
	// RemoteDNSFallback resolves a name the bridge does not know with the target's own getaddrinfo
	// (--remote-dns-fallback, Linux only).
	RemoteDNSFallback bool
	// RemoteDNSRequire fails the start of a Linux target that cannot prepare the preload adapter
	// (--remote-dns-require).
	RemoteDNSRequire bool
	// PermitForwardLocal and PermitForwardRemote permit the bridge's port forwards (--permit-forward-local/--permit-forward-remote).
	PermitForwardLocal, PermitForwardRemote bool
	// ForwardRemoteAllowPorts limits the ports remote forwards listen on (--forward-remote-allow-port); nil permits any port.
	ForwardRemoteAllowPorts policy.Ports
	// NoCompress refuses the channel frame compression that a bridge asks for (--no-compress).
	NoCompress bool
	// FinishOnEOF answers the requests already read before ending at the end of standard input
	// (--finish-on-eof); by default the end of input cancels them like an SSH disconnect.
	FinishOnEOF bool
	// MaxOutputBytes caps individual output streams (stdout, stderr, file content, etc.);
	// longer output is middle-truncated, keeping its head and tail.
	MaxOutputBytes int

	// MaxJobs limits how many job_start jobs may run at once, including PTY jobs (--max-jobs).
	// Zero means no limit.
	MaxJobs int

	// MaxExec limits how many exec_run and exec_sudo calls may run at once (--max-exec).
	// Zero means no limit.
	MaxExec int

	// DefaultTimeout is used when command execution tools omit a timeout.
	DefaultTimeout time.Duration

	// MaxTimeout caps client-requested timeouts.
	MaxTimeout time.Duration

	// WindowsShell is the default Windows shell (one of proc.WindowsShells).
	// It defaults to powershell, which produces UTF-8 output and receives scripts base64-encoded,
	// immune to cmd and SSH quoting; cmd remains available via --windows-shell or per-call shell="cmd".
	WindowsShell string

	// InitCommand is the startup initialization command line (--init-command); empty disables it.
	// It runs once after the MCP connection is established, with the same capture as env_init.
	InitCommand string
	// InitShell is the shell that interprets InitCommand (--init-shell); empty selects the default shell.
	InitShell string
	// InitTimeout limits startup initialization (--init-timeout); zero uses DefaultTimeout.
	// A value above MaxTimeout is a configuration error (see Validate).
	InitTimeout time.Duration

	// LogFile is the base path for daily JSON Lines audit logs (e.g., audit-2026-10-31.log; see package audit).
	// An empty string disables audit logging.
	LogFile string

	// LogMaxBytes is the size at which a daily audit log file rotates to numbered siblings
	// (--log-max-bytes); zero means no limit.
	LogMaxBytes int64

	// Policy configures access and output restrictions; the zero value imposes none.
	// DenyPrivate (--deny-private) stays off unless set, so loopback and private networks stay reachable.
	// DenyUnresolved (--deny-unresolved) stays off unless set. It applies only together with
	// DenyPrivate, and only to net_request_http that goes through a proxy.
	Policy policy.Options
}

// Default returns the default settings.
func Default() Config {
	return Config{
		MaxOutputBytes: 64 * 1024,
		MaxJobs:        32,
		MaxExec:        16,
		DefaultTimeout: 60 * time.Second,
		MaxTimeout:     30 * time.Minute,
		WindowsShell:   "powershell",
		LogFile:        defaultLogFile(),
		LogMaxBytes:    50 << 20,
	}
}

// Validate checks the settings.
func (c Config) Validate() error {
	if c.MaxOutputBytes < 1024 {
		return fmt.Errorf("max-output must be at least 1024 bytes: %d", c.MaxOutputBytes)
	}
	if c.MaxJobs < 0 {
		return fmt.Errorf("max-jobs must not be negative: %d", c.MaxJobs)
	}
	if c.MaxExec < 0 {
		return fmt.Errorf("max-exec must not be negative: %d", c.MaxExec)
	}
	if c.DefaultTimeout <= 0 || c.MaxTimeout < c.DefaultTimeout {
		return fmt.Errorf("invalid timeout: default=%s max=%s", c.DefaultTimeout, c.MaxTimeout)
	}
	if c.LogMaxBytes < 0 {
		return fmt.Errorf("log-max-bytes must not be negative: %d", c.LogMaxBytes)
	}
	if c.ForwardRemoteAllowPorts != nil && !c.PermitForwardRemote {
		return fmt.Errorf("--forward-remote-allow-port requires --permit-forward-remote")
	}
	if c.InitCommand == "" && (c.InitShell != "" || c.InitTimeout != 0) {
		return fmt.Errorf("--init-shell and --init-timeout require --init-command")
	}
	if c.InitTimeout < 0 {
		return fmt.Errorf("init-timeout must be positive: %s", c.InitTimeout)
	}
	if c.InitTimeout > c.MaxTimeout {
		return fmt.Errorf("init-timeout must be at most %s (--max-timeout): %s", c.MaxTimeout, c.InitTimeout)
	}
	if c.InitShell != "" {
		if err := proc.CheckShell(c.InitShell); err != nil {
			return fmt.Errorf("init-shell: %w", err)
		}
	}
	// The Windows shell is checked on every OS, so that a configuration fails the same way everywhere.
	if err := proc.CheckWindowsShell(c.WindowsShell); err != nil {
		return fmt.Errorf("windows-shell: %w", err)
	}
	return nil
}

// StartupInitTimeout is the time limit of startup initialization: InitTimeout, or DefaultTimeout
// when it is not set. Validate has checked that neither is above MaxTimeout.
func (c Config) StartupInitTimeout() time.Duration {
	if c.InitTimeout <= 0 {
		return c.DefaultTimeout
	}
	return c.InitTimeout
}

// TimeoutArg checks a time argument of a tool and converts it to a duration. The value is in unit
// (time.Second for timeout_sec, time.Millisecond for idle_ms). A value of 0 means the argument was
// omitted and gives def. A negative value, or one above MaxTimeout, is an error: the value is
// compared with the cap in its own unit before it is converted, so a huge value cannot overflow
// time.Duration.
//
//	timeout_sec must be at most 1800 (--max-timeout): 3600
func (c Config) TimeoutArg(name string, v int, unit, def time.Duration) (time.Duration, error) {
	if v < 0 {
		return 0, fmt.Errorf("%s must not be negative: %d", name, v)
	}
	if limit := int64(c.MaxTimeout / unit); int64(v) > limit {
		return 0, fmt.Errorf("%s must be at most %d (--max-timeout): %d", name, limit, v)
	}
	if v == 0 {
		return def, nil
	}
	return time.Duration(v) * unit, nil
}

// defaultLogFile returns the OS-specific default audit log path:
//
//   - Linux: $XDG_STATE_HOME/backscratcher/audit.log (default ~/.local/state/backscratcher/audit.log)
//   - Windows: %LOCALAPPDATA%\backscratcher\audit.log (the Linux path when LOCALAPPDATA is not set)
func defaultLogFile() string {
	if runtime.GOOS == "windows" {
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "backscratcher", "audit.log")
		}
	}
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, "backscratcher", "audit.log")
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".local", "state", "backscratcher", "audit.log")
	}
	return ""
}
