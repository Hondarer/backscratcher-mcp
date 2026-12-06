//go:build !windows

package server

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type sudoOut struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

// TestSudoPasswordNotLeaked verifies that a password passed to exec_sudo reaches neither the
// command's stdin nor the output when sudo does not prompt for one (e.g. NOPASSWD on CI).
func TestSudoPasswordNotLeaked(t *testing.T) {
	if exec.Command("sudo", "-n", "true").Run() != nil {
		t.Skip("needs sudo without a password")
	}
	before, _ := filepath.Glob(filepath.Join(os.TempDir(), "backscratcher-askpass-*"))
	cs := connect(t)
	const secret = "pw-not-for-the-command"
	out := testutil.Call[sudoOut](t, cs, "exec_sudo", map[string]any{"command": "cat; echo " + secret, "stdin": "hello\n", "password": secret})
	if out.ExitCode != 0 || out.Stdout != "hello\n[REDACTED]\n" {
		t.Fatalf("got %+v", out)
	}
	// Check only for newly left-behind directories, ignoring concurrent tests.
	after, _ := filepath.Glob(filepath.Join(os.TempDir(), "backscratcher-askpass-*"))
	for _, d := range after {
		if !slices.Contains(before, d) {
			t.Errorf("askpass directory left behind: %s", d)
		}
	}
}

// TestSudoProgressIsRedacted verifies that progress notifications of exec_sudo, which show the last
// output line, never carry the password, whether or not sudo asked for it (NOPASSWD on CI).
func TestSudoProgressIsRedacted(t *testing.T) {
	if exec.Command("sudo", "-n", "true").Run() != nil {
		t.Skip("needs sudo without a password")
	}
	const secret = "pw-in-progress-1234"
	msgs := progressMessages(t, policy.Options{}, "exec_sudo",
		map[string]any{"command": "echo token " + secret + "; sleep 2.5; echo done", "password": secret})
	var sawLine bool
	for _, m := range msgs {
		if strings.Contains(m, secret) {
			t.Errorf("progress message exposes the password: %q", m)
		}
		if strings.Contains(m, "last line:") && strings.Contains(m, "[REDACTED]") {
			sawLine = true
		}
	}
	if !sawLine {
		t.Errorf("no progress message showed the redacted last line: %q", msgs)
	}
}

// TestSudoPassword tests password-authenticated exec_sudo when BACKSCRATCHER_TEST_SUDO_PASSWORD is set.
func TestSudoPassword(t *testing.T) {
	password := os.Getenv("BACKSCRATCHER_TEST_SUDO_PASSWORD")
	if password == "" {
		t.Skip("set BACKSCRATCHER_TEST_SUDO_PASSWORD and run as a user whose sudo asks for it")
	}
	cs := connect(t)
	// Test failure cases before the valid password, as sudo caches successful authentication.
	out := testutil.Call[sudoOut](t, cs, "exec_sudo", map[string]any{"command": "id -un"})
	// sudo says "a password is required"; sudo-rs (the default sudo of Ubuntu 26.04) says
	// "interactive authentication is required".
	if out.ExitCode == 0 || !(strings.Contains(out.Stderr, "password") || strings.Contains(out.Stderr, "authentication")) {
		t.Errorf("without a password: %+v", out)
	}
	out = testutil.Call[sudoOut](t, cs, "exec_sudo", map[string]any{"command": "id -un", "password": "wrong-" + password})
	if out.ExitCode == 0 {
		t.Errorf("with a wrong password: %+v", out)
	}
	out = testutil.Call[sudoOut](t, cs, "exec_sudo", map[string]any{"command": "id -un", "password": password})
	if out.ExitCode != 0 || strings.TrimSpace(out.Stdout) != "root" || strings.Contains(out.Stderr, password) {
		t.Errorf("with the password: %+v", out)
	}
}
