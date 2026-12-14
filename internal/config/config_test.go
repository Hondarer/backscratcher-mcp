package config

import (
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

func TestClampTimeout(t *testing.T) {
	c := Config{DefaultTimeout: 60 * time.Second, MaxTimeout: 30 * time.Minute}
	tests := []struct {
		sec  int
		want time.Duration
	}{
		{sec: 0, want: 60 * time.Second},
		{sec: -1, want: 60 * time.Second},
		{sec: 1, want: time.Second},
		{sec: 60, want: 60 * time.Second},
		{sec: 1799, want: 1799 * time.Second},
		{sec: 1800, want: 30 * time.Minute},
		{sec: 1801, want: 30 * time.Minute},
	}
	for _, tc := range tests {
		if got := c.ClampTimeout(tc.sec); got != tc.want {
			t.Errorf("ClampTimeout(%d) = %s, want %s", tc.sec, got, tc.want)
		}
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
	c.InitTimeout = 30 * time.Minute
	if got := c.StartupInitTimeout(); got != 10*time.Minute {
		t.Errorf("InitTimeout above max = %s, want 10m0s", got)
	}
	c.InitTimeout = 0
	c.DefaultTimeout = 20 * time.Minute
	if got := c.StartupInitTimeout(); got != 10*time.Minute {
		t.Errorf("default above max = %s, want 10m0s", got)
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
