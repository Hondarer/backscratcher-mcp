package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/argsb64"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

func runCLI(args ...string) (code int, stdout, stderr string) {
	var out, errb bytes.Buffer
	code = root().Run(args, cmdline.IO{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb})
	return code, out.String(), errb.String()
}

func profileFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	// Only the user may write a profile, whatever access the temporary directory grants to others.
	dir := filepath.Join(t.TempDir(), "profiles")
	if err := ownerdir.Ensure(dir); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BACKSCRATCHER_PROFILE_DIR", dir)
	for name, content := range files {
		path := filepath.Join(dir, name+".json")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestProfileDirListShow(t *testing.T) {
	dir := profileFixture(t, map[string]string{
		"prod":   `{"command":["ssh","-T","prod host","/bs/backscratcher","--mcp"],"bridge":["--no-transfer"],"target":["--allow-path","/a b"],"description":"production\nhost"}`,
		"broken": `{"command":["ssh"],"oops":1}`,
	})
	code, out, _ := runCLI("profile", "dir")
	if code != 0 || strings.TrimSpace(out) != dir {
		t.Errorf("profile dir = %d, %q, want %q", code, out, dir)
	}
	code, out, _ = runCLI("profile", "list")
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if code != 0 || len(lines) != 2 || lines[1] != "prod\tproduction host" || !strings.HasPrefix(lines[0], "broken\t(unusable: ") || !strings.Contains(lines[0], "unknown key") {
		t.Errorf("profile list = %d, %q", code, out)
	}
	code, out, _ = runCLI("profile", "show", "prod")
	enc := argsb64.Encode([]string{"--allow-path", "/a b"})
	for _, want := range []string{"file: " + filepath.Join(dir, "prod.json"), "description: production host", `command: ["ssh", "-T", "prod host", "/bs/backscratcher", "--mcp"]`, "--args-b64: " + enc, "bridge --no-transfer -- ssh -T"} {
		if code != 0 || !strings.Contains(out, want) {
			t.Errorf("profile show = %d, missing %q in:\n%s", code, want, out)
		}
	}
	if code, _, errOut := runCLI("profile", "show", "nosuch"); code != cmdline.ExitFailure || !strings.Contains(errOut, "not found") {
		t.Errorf("profile show nosuch = %d, %q", code, errOut)
	}
	if code, _, errOut := runCLI("profile", "show", "../x"); code != cmdline.ExitFailure || !strings.Contains(errOut, "invalid profile name") {
		t.Errorf("profile show ../x = %d, %q", code, errOut)
	}
	if code, _, _ := runCLI("profile", "show"); code != cmdline.ExitUsage {
		t.Errorf("profile show without NAME = %d, want usage", code)
	}
	if code, _, _ := runCLI("profile", "list", "x"); code != cmdline.ExitUsage {
		t.Errorf("profile list x = %d, want usage", code)
	}
}

func TestProfileListWithoutDirectory(t *testing.T) {
	t.Setenv("BACKSCRATCHER_PROFILE_DIR", filepath.Join(t.TempDir(), "none"))
	if code, out, _ := runCLI("profile", "list"); code != 0 || out != "" {
		t.Errorf("profile list = %d, %q, want an empty list", code, out)
	}
}

func TestProfileShowRefusesWritableFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not permission bits on Windows")
	}
	dir := profileFixture(t, map[string]string{"open": `{"command":["ssh"]}`})
	if err := os.Chmod(filepath.Join(dir, "open.json"), 0o666); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCLI("profile", "show", "open"); code != cmdline.ExitFailure || !strings.Contains(errOut, "write") {
		t.Errorf("profile show of a writable file = %d, %q", code, errOut)
	}
}

// The bridge started with --profile reaches a real backscratcher as the target: the profile's
// command starts it, its target options (--allow-path, through --args-b64) take effect, and the target
// stays read-only by default. A COMMAND on the line replaces the command and the target options.
func TestBridgeProfileStartsTargetWithOptions(t *testing.T) {
	binary := build(t)
	command, _ := json.Marshal([]string{binary, "--mcp", "--no-log"})
	target, _ := json.Marshal([]string{"--allow-path", "only here"})
	profileFixture(t, map[string]string{"fake": `{"command":` + string(command) + `,"bridge":["--no-transfer"],"target":` + string(target) + `}`})

	for _, tt := range []struct {
		name string
		args []string
	}{
		{"profile command", []string{"bridge", "--profile", "fake"}},
		{"command on the line replaces it", []string{"bridge", "--profile", "fake", "--", binary, "--mcp", "--no-log", "--allow-write"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(binary, tt.args...)
			stdin, err := cmd.StdinPipe()
			if err != nil {
				t.Fatal(err)
			}
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { stdin.Close(); cmd.Process.Kill(); cmd.Wait() })
			send := func(m map[string]any) {
				b, _ := json.Marshal(m)
				if _, err := stdin.Write(append(b, '\n')); err != nil {
					t.Fatal(err)
				}
			}
			send(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "profile-test", "version": "1"}}})
			send(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
			send(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
			send(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": map[string]any{"name": "sys_get_info", "arguments": map[string]any{}}})
			got := make(chan map[int]string, 1)
			go func() {
				sc := bufio.NewScanner(stdout)
				sc.Buffer(nil, 4<<20)
				answers := map[int]string{}
				for sc.Scan() {
					var m struct {
						ID *int `json:"id"`
					}
					if json.Unmarshal(sc.Bytes(), &m) == nil && m.ID != nil && *m.ID >= 2 {
						if answers[*m.ID] = sc.Text(); len(answers) == 2 {
							got <- answers
							io.Copy(io.Discard, stdout)
							return
						}
					}
				}
				got <- answers
			}()
			select {
			case answers := <-got:
				list, info := answers[2], answers[3]
				if !strings.Contains(list, `"fs_read"`) {
					t.Fatalf("no tool list (stderr: %s): %.200s", stderr.String(), list)
				}
				if !strings.Contains(info, `"restrictions"`) && tt.name == "profile command" || !strings.Contains(info, `"hostname"`) {
					t.Fatalf("no answer of sys_get_info (stderr: %s): %.300s", stderr.String(), info)
				}
				// The first case runs without --allow-write: read-only by default.
				if tt.name == "profile command" && strings.Contains(list, `"fs_write"`) {
					t.Error("the target must be read-only by default")
				}
				if tt.name != "profile command" && !strings.Contains(list, `"fs_write"`) {
					t.Error("the COMMAND on the command line was not used")
				}
				if limited := strings.Contains(info, "only here"); limited != (tt.name == "profile command") {
					t.Errorf("--allow-path of the profile applied: %v; %.2000s", limited, info)
				}
				if tt.name != "profile command" && strings.Contains(list, `"transfer_push"`) {
					t.Error("the bridge options of the profile (--no-transfer) were not applied")
				}
			case <-time.After(60 * time.Second):
				t.Fatalf("no answer from the bridge (stderr: %s)", stderr.String())
			}
		})
	}
}

func TestBridgeProfileErrors(t *testing.T) {
	profileFixture(t, map[string]string{"bad": `{"command":["ssh"],"typo":1}`})
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"bridge", "--profile", "nosuch"}, "not found"},
		{[]string{"bridge", "--profile", "bad"}, "unknown key"},
		{[]string{"bridge", "--profile", "../bad"}, "invalid profile name"},
		{[]string{"bridge", "--profile"}, "needs a profile name"},
		{[]string{"session", "start", "--profile", "nosuch"}, "not found"},
		{[]string{"session", "start", "--profile", "bad", "--detach"}, "unknown key"},
	} {
		code, out, errOut := runCLI(tt.args...)
		if code != cmdline.ExitUsage || out != "" || !strings.Contains(errOut, tt.want) {
			t.Errorf("%v = %d, stdout %q, stderr %q, want a usage error containing %q", tt.args, code, out, errOut, tt.want)
		}
	}
}

func TestDoctor(t *testing.T) {
	bin := build(t)
	cmd, _ := json.Marshal([]string{bin, "--mcp", "--no-log", "--tools", "fs_read"})
	profileFixture(t, map[string]string{
		"dns":    `{"command":["must-not-run"],"bridge":["--remote-dns-allow-host","example.org"]}`,
		"proxy":  `{"command":["must-not-run"],"bridge":["--proxy"]}`,
		"socks":  `{"command":["must-not-run"],"bridge":["--forward-socks","1080"]}`,
		"probe":  `{"command":` + string(cmd) + `}`,
		"absent": `{"command":["absent-test-command-xyz"]}`,
		"option": `{"command":["must-not-run"],"bridge":["--bogus"]}`,
		"typo":   `{"comand":["must-not-run"]}`,
	})
	for _, tt := range []struct {
		name   string
		live   bool
		code   int
		want   string
		reason string // on standard error
	}{
		{"dns", false, 1, "profile: failed", "require --remote-dns"},
		{"dns", true, 1, "profile: failed", "require --remote-dns"},
		{"proxy", false, 1, "profile: failed", "--proxy-allow-host"},
		{"socks", false, 1, "profile: failed", "--forward-local-allow-host"},
		{"absent", false, 0, "command: skipped", ""},
		{"absent", true, 1, "command: failed", "executable file not found"},
		{"missing", false, 1, "profile: failed", "not found"},
		{"option", false, 1, "profile: failed", "-bogus"},
		{"typo", false, 1, "profile: failed", "comand"},
		{"probe", true, 0, "tools/list: ok (4)", ""},
	} {
		args := []string{"doctor", "--profile", tt.name}
		if tt.live {
			args = append(args, "--connect")
		}
		c, out, err := runCLI(args...)
		if c != tt.code || !strings.Contains(out, tt.want) || !strings.Contains(err, tt.reason) {
			t.Errorf("%v: %d %s %s", args, c, out, err)
		}
	}
}

// The reason of a failed connection includes what the command said, without secrets, control
// characters or text that the target put in a JSON-RPC error.
func TestDoctorCommandOutput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	script := func(s string) string {
		b, _ := json.Marshal(map[string]any{"command": []string{"sh", "-c", s}, "bridge": []string{"--no-transfer"}})
		return string(b)
	}
	profileFixture(t, map[string]string{
		"ssh": script(`printf 'Host key verification failed.\n\033[31mauthorization: bearer abc123\n' >&2; exit 255`),
		"rpc": script(`while read -r x; do id=$(printf %s "$x" | sed -n 's/.*"id":\([0-9]*\).*/\1/p'); echo '{"jsonrpc":"2.0","id":'$id',"error":{"code":-32001,"message":"planted-text"}}'; done`),
	})
	code, out, err := runCLI("doctor", "--profile", "ssh", "--connect")
	if code == 0 || !strings.Contains(out, "initialize: failed") || !strings.Contains(err, "command: Host key verification failed.") || !strings.Contains(err, "[REDACTED]") ||
		strings.Contains(err, "abc123") || strings.Contains(err, "\033") {
		t.Errorf("ssh: %d %q %q", code, out, err)
	}
	code, out, err = runCLI("doctor", "--profile", "rpc", "--connect")
	if code == 0 || !strings.Contains(out, "initialize: failed") || !strings.Contains(err, "-32001") || strings.Contains(out+err, "planted-text") {
		t.Errorf("rpc: %d %q %q", code, out, err)
	}
}
