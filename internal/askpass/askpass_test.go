//go:build !windows

package askpass

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if ran, code := Serve(); ran {
		os.Exit(code)
	}
	os.Exit(m.Run())
}

// TestAskpass runs the test binary as sudo would run the askpass helper.
func TestAskpass(t *testing.T) {
	env, cleanup, err := Env("p@ss w0rd")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	run := func() (string, error) {
		cmd := exec.Command(env["SUDO_ASKPASS"], "[sudo] password for someone: ")
		cmd.Env = append(os.Environ(), askpassEnv+"="+env[askpassEnv])
		out, err := cmd.Output()
		if ee, ok := err.(*exec.ExitError); ok {
			err = fmt.Errorf("%w: %s", err, ee.Stderr)
		}
		return string(out), err
	}
	for i := 0; i < passwordTries; i++ {
		if out, err := run(); err != nil || out != "p@ss w0rd\n" {
			t.Fatalf("try %d: %q, %v", i+1, out, err)
		}
	}
	// An extra prompt beyond passwordTries must fail rather than block.
	if out, err := run(); err == nil {
		t.Fatalf("extra try printed %q", out)
	}
	dir := env[askpassEnv]
	cleanup()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("named pipe left behind: %v", err)
	}
}

func TestAskpassCleanupStopsFeeder(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 20 {
		env, cleanup, err := Env("pw")
		if err != nil {
			t.Fatal(err)
		}
		fifo := env[askpassEnv]
		cleanup()
		cleanup() // idempotent
		if _, err := os.Stat(filepath.Dir(fifo)); !os.IsNotExist(err) {
			t.Fatalf("directory left behind: %v", err)
		}
	}
	// Close must have waited for every feeder.
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if n := runtime.NumGoroutine(); n > before {
		t.Errorf("goroutines: %d before, %d after", before, n)
	}
}

func TestAskpassContextEndCleansUp(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	env, cleanup, err := EnvContext(ctx, "pw")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	dir := filepath.Dir(env[askpassEnv])
	cancel()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the FIFO directory was not removed after the context ended")
}

func TestAskpassPartialUseThenCleanup(t *testing.T) {
	env, cleanup, err := Env("pw")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(env["SUDO_ASKPASS"], "prompt: ")
	cmd.Env = append(os.Environ(), askpassEnv+"="+env[askpassEnv])
	if out, err := cmd.Output(); err != nil || string(out) != "pw\n" {
		t.Fatalf("%q, %v", out, err)
	}
	cleanup() // two tries unused: must not hang
}

func TestCheckPassword(t *testing.T) {
	for _, pw := range []string{"a\nb", "a\rb", "a\r\n", "\n"} {
		if err := CheckPassword(pw); err == nil {
			t.Errorf("CheckPassword(%q) accepted a line break", pw)
		}
		if _, _, err := Env(pw); err == nil {
			t.Errorf("Env(%q) accepted a line break", pw)
		}
	}
	if err := CheckPassword("p@ss w0rd"); err != nil {
		t.Error(err)
	}
	if err := CheckPassword(strings.Repeat("x", maxPasswordBytes+1)); err == nil {
		t.Error("an overlong password was accepted")
	}
}
