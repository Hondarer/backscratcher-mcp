package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"slices"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/argsb64"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/profile"
)

const registerUsage = `usage: backscratcher register --agent AGENT --name NAME [--bridge PATH] --profile PROFILE [BRIDGE_OPTIONS] [-- COMMAND [TARGET_OPTIONS]]
       backscratcher register --agent AGENT --name NAME [--bridge PATH] [BRIDGE_OPTIONS] -- COMMAND [TARGET_OPTIONS]

Print the command or config snippet that registers the local bridge as an MCP server of an agent.
Nothing is run or written.

AGENT is one of:
  claude   a 'claude mcp add' command (PowerShell on Windows, a POSIX shell elsewhere)
  codex    the [mcp_servers.NAME] table of ~/.codex/config.toml
  copilot  the mcpServers entry of Copilot CLI's mcp-config.json
  vscode   the servers entry of .vscode/mcp.json
  agy      the mcpServers entry of Antigravity's MCP configuration
  json     a generic { "command", "args" } object

NAME is the server name in the agent (letters, digits, '_' and '-'; starting with a letter or
digit). PATH is the local backscratcher to register (default: the running backscratcher).
BRIDGE_OPTIONS are options of backscratcher bridge. COMMAND starts backscratcher on the target,
up to --mcp; options after --mcp are the target's options. If any target option contains a
character outside A-Za-z0-9_@%+=:./- (including commas, spaces, quotes, $, or \), all target
options after --mcp are encoded as one --args-b64 value ('backscratcher args encode') so they
reach the target unchanged.

--profile PROFILE registers 'bridge --profile PROFILE'; the profile must exist and pass the
checks of backscratcher bridge --profile. BRIDGE_OPTIONS and -- COMMAND after it are added to
the registered command line as they are.
`

// registerAgents lists the values of --agent.
var registerAgents = []string{"claude", "codex", "copilot", "vscode", "agy", "json"}

var registerName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

func registerMain(args []string, cio cmdline.IO) int {
	const prog = "backscratcher register"
	if len(args) > 0 && cmdline.IsHelp(args[0]) {
		fmt.Fprint(cio.Stdout, registerUsage)
		return cmdline.ExitOK
	}
	usage := func(format string, a ...any) int {
		return cmdline.Usage(cio.Stderr, prog, registerUsage, format, a...)
	}
	head, tail, hasCommand := args, []string(nil), false
	if i := slices.Index(args, "--"); i >= 0 {
		head, tail, hasCommand = args[:i], args[i+1:], true
	}
	var agent, name, bridgePath, profileName string
	var bridgeOpts []string
	set := map[string]*string{"agent": &agent, "name": &name, "bridge": &bridgePath, "profile": &profileName}
	seen := map[string]bool{}
	for i := 0; i < len(head); i++ {
		opt, value, inline := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(head[i], "-"), "-"), "=")
		to := set[opt]
		if !strings.HasPrefix(head[i], "-") || to == nil {
			if cmdline.IsHelp(head[i]) {
				fmt.Fprint(cio.Stdout, registerUsage)
				return cmdline.ExitOK
			}
			bridgeOpts = append(bridgeOpts, head[i])
			continue
		}
		if !inline {
			if i+1 >= len(head) {
				return usage("--%s needs a value", opt)
			}
			i++
			value = head[i]
		}
		if seen[opt] {
			return usage("--%s is given more than once", opt)
		}
		seen[opt] = true
		*to = value
	}
	switch {
	case agent == "":
		return usage("--agent is required (%s)", strings.Join(registerAgents, ", "))
	case !slices.Contains(registerAgents, agent):
		return usage("unknown agent %q (use %s)", agent, strings.Join(registerAgents, ", "))
	case name == "":
		return usage("--name is required")
	case !registerName.MatchString(name):
		return usage("invalid name %q: use letters, digits, '_' and '-', starting with a letter or digit", name)
	case profileName == "" && (!hasCommand || len(tail) == 0):
		return usage("give --profile PROFILE or -- COMMAND")
	case seen["bridge"] && bridgePath == "":
		return usage("--bridge needs a path")
	}
	if bridgePath == "" {
		self, err := os.Executable()
		if err != nil {
			fmt.Fprintf(cio.Stderr, "backscratcher: %v\n", err)
			return cmdline.ExitFailure
		}
		bridgePath = self
	}
	argv := []string{"bridge"}
	if profileName != "" {
		if _, err := profile.Load(profileName); err != nil {
			fmt.Fprintf(cio.Stderr, "backscratcher: %v\n", err)
			return cmdline.ExitFailure
		}
		argv = append(argv, "--profile", profileName)
	}
	argv = append(argv, bridgeOpts...)
	if hasCommand {
		argv = append(argv, "--")
		argv = append(argv, commandWithTarget(tail)...)
	}
	sh := shellPOSIX
	if runtime.GOOS == "windows" {
		sh = shellPowerShell
	}
	out, err := registration(agent, name, bridgePath, argv, sh)
	if err != nil {
		return usage("%v", err)
	}
	fmt.Fprint(cio.Stdout, out)
	return cmdline.ExitOK
}

// commandWithTarget returns COMMAND [TARGET_OPTIONS]: the command ends at the first --mcp, and the
// options after it are the target's. When any of them is not a plain word, all of them become one
// --args-b64 value (an option and its value cannot be separated).
func commandWithTarget(command []string) []string {
	i := slices.Index(command, "--mcp")
	if i < 0 || i == len(command)-1 {
		return command
	}
	target := command[i+1:]
	if !slices.ContainsFunc(target, func(s string) bool { return !plainArg(s) }) {
		return command
	}
	return append(slices.Clone(command[:i+1]), "--"+argsb64.Option, argsb64.Encode(target))
}

// registration returns the text that registers command bridgePath with args for agent. sh is the
// quoting of the shell commands.
func registration(agent, name, bridgePath string, args []string, sh shell) (string, error) {
	switch agent {
	case "claude":
		return sh.line(append([]string{"claude", "mcp", "add", name, "--", bridgePath}, args...)) + "\n", nil
	case "codex":
		return fmt.Sprintf("[mcp_servers.%s]\ncommand = %s\nargs = %s\n", name, tomlString(bridgePath), tomlArray(args)), nil
	case "vscode":
		return fmt.Sprintf("{\n  \"servers\": {\n    %s: {\n      \"type\": \"stdio\",\n      \"command\": %s,\n      \"args\": %s\n    }\n  }\n}\n",
			jsonString(name), jsonString(bridgePath), jsonArray(args)), nil
	case "copilot":
		return fmt.Sprintf("{\n  \"mcpServers\": {\n    %s: {\n      \"type\": \"local\",\n      \"command\": %s,\n      \"args\": %s,\n      \"tools\": [\"*\"]\n    }\n  }\n}\n",
			jsonString(name), jsonString(bridgePath), jsonArray(args)), nil
	case "agy":
		return fmt.Sprintf("{\n  \"mcpServers\": {\n    %s: {\n      \"command\": %s,\n      \"args\": %s\n    }\n  }\n}\n",
			jsonString(name), jsonString(bridgePath), jsonArray(args)), nil
	case "json":
		return fmt.Sprintf("{\n  \"command\": %s,\n  \"args\": %s\n}\n", jsonString(bridgePath), jsonArray(args)), nil
	}
	return "", errors.New("unknown agent " + agent)
}

// tomlString writes s as a TOML basic string.
func tomlString(s string) string {
	var b bytes.Buffer
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\u%04X`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func tomlArray(a []string) string {
	q := make([]string, len(a))
	for i, s := range a {
		q[i] = tomlString(s)
	}
	return "[" + strings.Join(q, ", ") + "]"
}
