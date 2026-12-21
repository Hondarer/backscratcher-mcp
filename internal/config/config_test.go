package config

import (
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

func TestDefault(t *testing.T) {
	c := Default()
	if c.MaxOutputBytes != 64*1024 {
		t.Errorf("MaxOutputBytes = %d, want %d", c.MaxOutputBytes, 64*1024)
	}
	if c.MaxJobs != 32 {
		t.Errorf("MaxJobs = %d, want 32", c.MaxJobs)
	}
	if c.MaxExec != 16 {
		t.Errorf("MaxExec = %d, want 16", c.MaxExec)
	}
	if c.DefaultTimeout != 60*time.Second {
		t.Errorf("DefaultTimeout = %s, want 1m0s", c.DefaultTimeout)
	}
	if c.MaxTimeout != 30*time.Minute {
		t.Errorf("MaxTimeout = %s, want 30m0s", c.MaxTimeout)
	}
	if c.WindowsShell != "powershell" {
		t.Errorf("WindowsShell = %q, want powershell", c.WindowsShell)
	}
	if c.LogFile != defaultLogFile() {
		t.Errorf("LogFile = %q, want %q", c.LogFile, defaultLogFile())
	}
	if c.PermitProxy || c.RemoteDNS || c.RemoteDNSConfigure || c.RemoteDNSFallback || c.PermitForwardLocal || c.PermitForwardRemote || c.FinishOnEOF {
		t.Errorf("Default() enabled an optional feature: %+v", c)
	}
	if c.InitCommand != "" || c.InitShell != "" || c.InitTimeout != 0 || c.ForwardRemoteAllowPorts != nil {
		t.Errorf("Default() set init or port limits: %+v", c)
	}
	if err := c.Validate(); err != nil {
		t.Errorf("Default().Validate() = %v", err)
	}
}

func TestValidate(t *testing.T) {
	shell := proc.Shells()[0]
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr string
	}{
		{name: "default"},
		{name: "max output at minimum", mutate: func(c *Config) { c.MaxOutputBytes = 1024 }},
		{name: "max output just below minimum", mutate: func(c *Config) { c.MaxOutputBytes = 1023 }, wantErr: "max-output"},
		{name: "max output zero", mutate: func(c *Config) { c.MaxOutputBytes = 0 }, wantErr: "max-output"},
		{name: "max output negative", mutate: func(c *Config) { c.MaxOutputBytes = -1 }, wantErr: "max-output"},
		{name: "max jobs zero", mutate: func(c *Config) { c.MaxJobs = 0 }},
		{name: "max jobs positive", mutate: func(c *Config) { c.MaxJobs = 4 }},
		{name: "max jobs negative", mutate: func(c *Config) { c.MaxJobs = -1 }, wantErr: "max-jobs must not be negative: -1"},
		{name: "max exec zero", mutate: func(c *Config) { c.MaxExec = 0 }},
		{name: "max exec positive", mutate: func(c *Config) { c.MaxExec = 4 }},
		{name: "max exec negative", mutate: func(c *Config) { c.MaxExec = -1 }, wantErr: "max-exec must not be negative: -1"},
		{name: "default timeout zero", mutate: func(c *Config) { c.DefaultTimeout = 0 }, wantErr: "invalid timeout"},
		{name: "default timeout negative", mutate: func(c *Config) { c.DefaultTimeout = -time.Second }, wantErr: "invalid timeout"},
		{name: "max timeout equal to default", mutate: func(c *Config) { c.MaxTimeout = c.DefaultTimeout }},
		{name: "max timeout just below default", mutate: func(c *Config) { c.MaxTimeout = c.DefaultTimeout - time.Nanosecond }, wantErr: "invalid timeout"},
		{name: "max timeout zero", mutate: func(c *Config) { c.MaxTimeout = 0 }, wantErr: "invalid timeout"},
		{name: "nil remote ports"},
		{name: "empty remote ports without permit", mutate: func(c *Config) { c.ForwardRemoteAllowPorts = policy.Ports{} }, wantErr: "--forward-remote-allow-port"},
		{name: "remote ports without permit", mutate: func(c *Config) {
			c.ForwardRemoteAllowPorts = policy.Ports{{Lo: 80, Hi: 80}}
		}, wantErr: "--forward-remote-allow-port"},
		{name: "remote ports with permit", mutate: func(c *Config) {
			c.PermitForwardRemote = true
			c.ForwardRemoteAllowPorts = policy.Ports{{Lo: 80, Hi: 90}}
		}},
		{name: "init shell without command", mutate: func(c *Config) { c.InitShell = shell }, wantErr: "require --init-command"},
		{name: "init timeout without command", mutate: func(c *Config) { c.InitTimeout = time.Second }, wantErr: "require --init-command"},
		{name: "init shell and timeout without command", mutate: func(c *Config) {
			c.InitShell = shell
			c.InitTimeout = time.Second
		}, wantErr: "require --init-command"},
		{name: "negative init timeout", mutate: func(c *Config) {
			c.InitCommand = "true"
			c.InitTimeout = -time.Nanosecond
		}, wantErr: "init-timeout must be positive"},
		{name: "init timeout at max timeout", mutate: func(c *Config) {
			c.InitCommand = "true"
			c.InitTimeout = c.MaxTimeout
		}},
		{name: "init timeout above max timeout", mutate: func(c *Config) {
			c.InitCommand = "true"
			c.InitTimeout = c.MaxTimeout + time.Nanosecond
		}, wantErr: "init-timeout must be at most 30m0s (--max-timeout): 30m0.000000001s"},
		{name: "zero init timeout with command", mutate: func(c *Config) {
			c.InitCommand = "true"
			c.InitTimeout = 0
		}},
		{name: "init command shell and timeout", mutate: func(c *Config) {
			c.InitCommand = "true"
			c.InitShell = shell
			c.InitTimeout = time.Second
		}},
		{name: "unsupported init shell", mutate: func(c *Config) {
			c.InitCommand = "true"
			c.InitShell = "not-a-shell"
		}, wantErr: "init-shell"},
		{name: "empty windows shell", mutate: func(c *Config) { c.WindowsShell = "" }, wantErr: "windows-shell"},
		{name: "unsupported windows shell", mutate: func(c *Config) { c.WindowsShell = "bash" }, wantErr: "windows-shell"},
	}
	for _, name := range proc.WindowsShells() {
		shellName := name
		tests = append(tests, struct {
			name    string
			mutate  func(*Config)
			wantErr string
		}{name: "windows shell " + shellName, mutate: func(c *Config) { c.WindowsShell = shellName }})
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := Default()
			if tc.mutate != nil {
				tc.mutate(&c)
			}
			err := c.Validate()
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() = %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Validate() = %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestTimeoutArg(t *testing.T) {
	c := Config{DefaultTimeout: 60 * time.Second, MaxTimeout: 30 * time.Minute}
	tests := []struct {
		name string
		v    int
		unit time.Duration
		def  time.Duration
		want time.Duration
		err  string
	}{
		{name: "omitted", v: 0, unit: time.Second, def: c.DefaultTimeout, want: 60 * time.Second},
		{name: "omitted without a default", v: 0, unit: time.Second, want: 0},
		{name: "one", v: 1, unit: time.Second, def: c.DefaultTimeout, want: time.Second},
		{name: "below the cap", v: 1799, unit: time.Second, def: c.DefaultTimeout, want: 1799 * time.Second},
		{name: "at the cap", v: 1800, unit: time.Second, def: c.DefaultTimeout, want: 30 * time.Minute},
		{name: "above the cap", v: 1801, unit: time.Second, def: c.DefaultTimeout, err: "timeout_sec must be at most 1800 (--max-timeout): 1801"},
		{name: "the example of the specification", v: 3600, unit: time.Second, err: "timeout_sec must be at most 1800 (--max-timeout): 3600"},
		{name: "negative", v: -1, unit: time.Second, def: c.DefaultTimeout, err: "timeout_sec must not be negative: -1"},
		// 9223372037 seconds is above what time.Duration holds; the comparison is made in seconds.
		{name: "overflowing seconds", v: 9223372037, unit: time.Second, err: "timeout_sec must be at most 1800 (--max-timeout): 9223372037"},
		{name: "max int", v: math.MaxInt, unit: time.Second, err: "must be at most 1800"},
		{name: "milliseconds at the cap", v: 1800000, unit: time.Millisecond, want: 30 * time.Minute},
		{name: "milliseconds above the cap", v: 1800001, unit: time.Millisecond, err: "idle_ms must be at most 1800000 (--max-timeout): 1800001"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			name := "timeout_sec"
			if tc.unit == time.Millisecond {
				name = "idle_ms"
			}
			got, err := c.TimeoutArg(name, tc.v, tc.unit, tc.def)
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("TimeoutArg(%d) = %s, %v, want error containing %q", tc.v, got, err, tc.err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("TimeoutArg(%d) = %s, %v, want %s", tc.v, got, err, tc.want)
			}
		})
	}
}

func TestStartupInitTimeout(t *testing.T) {
	c := Config{DefaultTimeout: 60 * time.Second, MaxTimeout: 10 * time.Minute}
	if got := c.StartupInitTimeout(); got != 60*time.Second {
		t.Errorf("unset InitTimeout = %s, want 1m0s", got)
	}
	c.InitTimeout = -time.Second
	if got := c.StartupInitTimeout(); got != 60*time.Second {
		t.Errorf("negative InitTimeout = %s, want the default", got)
	}
	c.InitTimeout = 2 * time.Minute
	if got := c.StartupInitTimeout(); got != 2*time.Minute {
		t.Errorf("InitTimeout = %s, want 2m0s", got)
	}
	c.InitTimeout = 10 * time.Minute
	if got := c.StartupInitTimeout(); got != 10*time.Minute {
		t.Errorf("InitTimeout at max = %s, want 10m0s", got)
	}
}

func TestDefaultLogFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Run("localappdata", func(t *testing.T) {
			t.Setenv("LOCALAPPDATA", `C:\Users\me\AppData\Local`)
			want := filepath.Join(`C:\Users\me\AppData\Local`, "backscratcher", "audit.log")
			if got := defaultLogFile(); got != want {
				t.Errorf("defaultLogFile() = %q, want %q", got, want)
			}
		})
	}

	t.Run("xdg state home", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Setenv("LOCALAPPDATA", "")
		}
		dir := filepath.Join(t.TempDir(), "state")
		t.Setenv("XDG_STATE_HOME", dir)
		want := filepath.Join(dir, "backscratcher", "audit.log")
		if got := defaultLogFile(); got != want {
			t.Errorf("defaultLogFile() = %q, want %q", got, want)
		}
	})

	t.Run("home", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Setenv("LOCALAPPDATA", "")
		}
		t.Setenv("XDG_STATE_HOME", "")
		home, err := os.UserHomeDir()
		if err != nil {
			t.Fatal(err)
		}
		want := filepath.Join(home, ".local", "state", "backscratcher", "audit.log")
		if got := defaultLogFile(); got != want {
			t.Errorf("defaultLogFile() = %q, want %q", got, want)
		}
	})
}
