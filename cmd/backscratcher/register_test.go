package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/argsb64"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

// updateGolden rewrites the golden files: UPDATE_GOLDEN=1 go test ./cmd/backscratcher -run Register
var updateGolden = os.Getenv("UPDATE_GOLDEN") != ""

func checkGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", "register", name+".golden")
	if updateGolden {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// A checkout with CRLF line endings must not fail the comparison.
	if w := strings.ReplaceAll(string(want), "\r\n", "\n"); got != w {
		t.Errorf("%s differs from %s\ngot:\n%s\nwant:\n%s", name, path, got, w)
	}
}

var (
	sshBridgeArgs = []string{"bridge", "--", "ssh", "-T", "-o", "BatchMode=yes", "hop1", "ssh", "-T", "-o", "BatchMode=yes", "target", "/tmp/backscratcher-1000/backscratcher", "--mcp"}
	oddCommand    = []string{"ssh", "-T", "my host", "C:\\Program Files\\bs\\backscratcher.exe", "--mcp", "--allow-path", `C:\work dir`, "--deny-command", `rm -rf "$HOME" it's`}
)

func TestRegisterGolden(t *testing.T) {
	odd := append([]string{"bridge", "--proxy", "--proxy-allow-host", "api.example.com:443", "--"}, commandWithTarget(oddCommand)...)
	for _, tt := range []struct {
		name, agent, bridge string
		args                []string
		sh                  shell
	}{
		{"claude_posix", "claude", "/path/to/backscratcher", sshBridgeArgs, shellPOSIX},
		{"claude_powershell", "claude", `C:\Program Files\bs\backscratcher.exe`, sshBridgeArgs, shellPowerShell},
		{"claude_posix_odd", "claude", "/home/it's me/bin/backscratcher", odd, shellPOSIX},
		{"claude_powershell_odd", "claude", `C:\Users\it's me\backscratcher.exe`, odd, shellPowerShell},
		{"claude_profile", "claude", "/path/to/backscratcher", []string{"bridge", "--profile", "prod"}, shellPOSIX},
		{"codex", "codex", "/path/to/backscratcher", sshBridgeArgs, shellPOSIX},
		{"codex_odd", "codex", `C:\Users\it's me\backscratcher.exe`, odd, shellPOSIX},
		{"copilot", "copilot", "/path/to/backscratcher", sshBridgeArgs, shellPOSIX},
		{"vscode", "vscode", "/path/to/backscratcher", sshBridgeArgs, shellPOSIX},
		{"vscode_odd", "vscode", `C:\Users\it's me\backscratcher.exe`, odd, shellPOSIX},
		{"agy", "agy", "/path/to/backscratcher", sshBridgeArgs, shellPOSIX},
		{"json", "json", "/path/to/backscratcher", sshBridgeArgs, shellPOSIX},
		{"json_profile", "json", "/path/to/backscratcher", []string{"bridge", "--profile", "prod"}, shellPOSIX},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := registration(tt.agent, "backscratcher-target", tt.bridge, tt.args, tt.sh)
			if err != nil {
				t.Fatal(err)
			}
			checkGolden(t, tt.name, got)
		})
	}
}

func TestRegisterSkillExamplesMatch(t *testing.T) {
	// The examples of the backscratcher-connect skill and docs/ja/coding-agents.md are the formats register prints.
	got, _ := registration("claude", "backscratcher-target", "/path/to/backscratcher", sshBridgeArgs, shellPOSIX)
	want := "claude mcp add backscratcher-target -- /path/to/backscratcher bridge -- ssh -T -o BatchMode=yes hop1 ssh -T -o BatchMode=yes target /tmp/backscratcher-1000/backscratcher --mcp\n"
	if got != want {
		t.Errorf("claude = %q, want %q", got, want)
	}
	got, _ = registration("vscode", "backscratcher-target", "/path/to/backscratcher", sshBridgeArgs, shellPOSIX)
	want = `{
  "servers": {
    "backscratcher-target": {
      "type": "stdio",
      "command": "/path/to/backscratcher",
      "args": ["bridge", "--", "ssh", "-T", "-o", "BatchMode=yes", "hop1", "ssh", "-T", "-o", "BatchMode=yes", "target", "/tmp/backscratcher-1000/backscratcher", "--mcp"]
    }
  }
}
`
	if got != want {
		t.Errorf("vscode = %q, want %q", got, want)
	}
}

func TestCommandWithTarget(t *testing.T) {
	plain := []string{"ssh", "-T", "t", "/bs", "--mcp", "--redact", "--allow-path", "/work"}
	if got := commandWithTarget(plain); strings.Join(got, " ") != strings.Join(plain, " ") {
		t.Errorf("plain target options changed: %q", got)
	}
	for _, c := range [][]string{{"ssh", "t", "/bs", "--mcp"}, {"ssh", "t", "/bs"}, {"ssh", "--mcp"}} {
		if got := commandWithTarget(c); strings.Join(got, " ") != strings.Join(c, " ") {
			t.Errorf("commandWithTarget(%q) = %q", c, got)
		}
	}
	for _, special := range []string{"a b", `a"b`, "a'b", "$HOME", `C:\x`, "a;b", "a,b", "a*b", "~", ""} {
		c := []string{"ssh", "t", "/bs", "--mcp", "--redact", "--allow-path", special}
		got := commandWithTarget(c)
		if len(got) != 6 || got[3] != "--mcp" || got[4] != "--args-b64" {
			t.Fatalf("target option %q: got %q", special, got)
		}
		dec, err := decodeArgs(got[5])
		if err != nil || strings.Join(dec, "\x00") != strings.Join(c[4:], "\x00") {
			t.Errorf("target option %q: --args-b64 decodes to %q, %v", special, dec, err)
		}
		if got[5] != argsb64.Encode(c[4:]) {
			t.Errorf("target option %q: not the value of args encode", special)
		}
	}
}

func TestShellQuote(t *testing.T) {
	for _, tt := range []struct {
		sh   shell
		word string
		want string
	}{
		{shellPOSIX, "plain-word_1.2/x:y=z@h+%", "plain-word_1.2/x:y=z@h+%"},
		{shellPOSIX, "", "''"},
		{shellPOSIX, "a b", "'a b'"},
		{shellPOSIX, "it's", `'it'\''s'`},
		{shellPOSIX, `$HOME "x" \ ; * ~ a,b`, `'$HOME "x" \ ; * ~ a,b'`},
		{shellPowerShell, "a b", "'a b'"},
		{shellPowerShell, "it's", "'it''s'"},
		{shellPowerShell, `C:\Program Files\x`, `'C:\Program Files\x'`},
		{shellPowerShell, "a,b", "'a,b'"},
		{shellPowerShell, "$env:X", "'$env:X'"},
		{shellPowerShell, "", "''"},
	} {
		if got := tt.sh.quote(tt.word); got != tt.want {
			t.Errorf("quote(%d, %q) = %s, want %s", tt.sh, tt.word, got, tt.want)
		}
	}
	if got := shellPowerShell.line([]string{`C:\Program Files\bs.exe`, "bridge"}); got != `& 'C:\Program Files\bs.exe' bridge` {
		t.Errorf("PowerShell line = %s", got)
	}
	if got := shellPowerShell.line([]string{"claude", "mcp", "add", "x"}); got != "claude mcp add x" {
		t.Errorf("PowerShell line = %s", got)
	}
}

func TestTomlAndJSONEscapes(t *testing.T) {
	if got := tomlString("a\"b\\c\n\t\x01é"); got != `"a\"b\\c\n\t\u0001é"` {
		t.Errorf("tomlString = %s", got)
	}
	if got := jsonString("<a&b>\"\\\n"); got != `"<a&b>\"\\\n"` {
		t.Errorf("jsonString = %s", got)
	}
}

func TestRegisterCommand(t *testing.T) {
	profileFixture(t, map[string]string{"prod": `{"command":["ssh","-T","t","/bs","--mcp"]}`})
	code, out, errOut := runCLI("register", "--agent", "claude", "--name", "srv", "--bridge", "/b/bs", "--profile", "prod")
	if code != 0 || errOut != "" || out != "claude mcp add srv -- /b/bs bridge --profile prod\n" {
		t.Errorf("register --profile = %d, %q, %q", code, out, errOut)
	}
	// Bridge options and a COMMAND are kept in order; the target options become --args-b64 when special.
	code, out, _ = runCLI("register", "--agent", "json", "--name", "srv", "--bridge", "/b/bs", "--proxy", "--proxy-allow-host", "h:443", "--", "ssh", "t", "/bs", "--mcp", "--allow-path", "a b")
	want := `{
  "command": "/b/bs",
  "args": ["bridge", "--proxy", "--proxy-allow-host", "h:443", "--", "ssh", "t", "/bs", "--mcp", "--args-b64", "` + argsb64.Encode([]string{"--allow-path", "a b"}) + `"]
}
`
	if code != 0 || out != want {
		t.Errorf("register = %d\n%s\nwant\n%s", code, out, want)
	}
	// Without --bridge, the running binary is registered.
	code, out, _ = runCLI("register", "--agent", "json", "--name", "srv", "--", "ssh", "t", "/bs", "--mcp")
	self, _ := os.Executable()
	if code != 0 || !strings.Contains(out, jsonString(self)) {
		t.Errorf("register without --bridge = %d, %q, want %s", code, out, self)
	}
	// Equals forms.
	if code, out, _ = runCLI("register", "--agent=json", "--name=srv", "--bridge=/b", "--", "ssh", "--mcp"); code != 0 || !strings.Contains(out, `"/b"`) {
		t.Errorf("register with = forms = %d, %q", code, out)
	}
}

func TestRegisterUsageErrors(t *testing.T) {
	profileFixture(t, map[string]string{"prod": `{"command":["ssh"]}`})
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"--name", "n", "--", "ssh"}, "--agent is required"},
		{[]string{"--agent", "nosuch", "--name", "n", "--", "ssh"}, "unknown agent"},
		{[]string{"--agent", "json", "--", "ssh"}, "--name is required"},
		{[]string{"--agent", "json", "--name", "a b", "--", "ssh"}, "invalid name"},
		{[]string{"--agent", "json", "--name", "a.b", "--", "ssh"}, "invalid name"},
		{[]string{"--agent", "json", "--name", "-a", "--", "ssh"}, "invalid name"},
		{[]string{"--agent", "json", "--name", "n"}, "give --profile"},
		{[]string{"--agent", "json", "--name", "n", "--"}, "give --profile"},
		{[]string{"--agent", "json", "--name", "n", "--agent", "claude", "--", "ssh"}, "more than once"},
		{[]string{"--agent", "json", "--name"}, "needs a value"},
		{[]string{"--agent", "json", "--name", "n", "--bridge", "", "--", "ssh"}, "--bridge needs a path"},
	} {
		code, out, errOut := runCLI(append([]string{"register"}, tt.args...)...)
		if code != cmdline.ExitUsage || out != "" || !strings.Contains(errOut, tt.want) {
			t.Errorf("register %v = %d, %q, %q, want a usage error with %q", tt.args, code, out, errOut, tt.want)
		}
	}
	// A profile that does not exist or fails its checks is a failure, and nothing is printed.
	code, out, errOut := runCLI("register", "--agent", "json", "--name", "n", "--profile", "nosuch")
	if code != cmdline.ExitFailure || out != "" || !strings.Contains(errOut, "not found") {
		t.Errorf("register --profile nosuch = %d, %q, %q", code, out, errOut)
	}
	if code, out, _ := runCLI("register", "--help"); code != 0 || !strings.Contains(out, "usage: backscratcher register") {
		t.Errorf("register --help = %d, %q", code, out)
	}
	if code, out, errOut := runCLI("register", "--agent", "claude", "--help"); code != 0 || errOut != "" || !strings.Contains(out, "usage: backscratcher register") {
		t.Errorf("register --agent claude --help = %d, %q, %q", code, out, errOut)
	}
	// --help after -- belongs to the target command, not register itself.
	if code, out, errOut := runCLI("register", "--agent", "json", "--name", "n", "--bridge", "/b", "--", "ssh", "--help"); code != 0 || errOut != "" || !strings.Contains(out, `"--help"`) {
		t.Errorf("register -- ssh --help = %d, %q, %q", code, out, errOut)
	}
}
