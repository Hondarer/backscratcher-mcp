---
name: backscratcher-cli
description: Use a backscratcher target (an SSH host or container prepared with the backscratcher-connect skill) through shell commands when the agent cannot use MCP servers, for example because registering MCP servers is disabled. Starts a local backscratcher session, lists the tools, calls them with backscratcher call, and stops the session. Use for requests such as "operate target with backscratcher, but MCP is not allowed here" or "use backscratcher from the command line".
---

# Using a backscratcher target without MCP

`backscratcher session start` keeps the connection to the target (the same bridge that `backscratcher bridge` runs for MCP clients) running on this machine. `backscratcher call TOOL ...` and `backscratcher tools` connect to that session once per command, so an agent that can only run shell commands gets the same tools as through MCP: `exec_run`, `job_*`, `fs_*`, `search_*`, `transfer_push`, `transfer_pull`, `forward_*` and the rest.

If the backscratcher tools are already available to you through MCP, use them instead of this skill.

The user documentation is `docs/en/cli-without-mcp.md`.

## Before you start

1. **Check that the user's organization allows it.** A rule that disables MCP may mean "agents must not reach other machines", not just "no MCP servers". Before the first use, ask the user to confirm that their policy allows using the target through shell commands. Do not use this skill to work around a restriction the user has not cleared.
2. **The target must be prepared.** Use the `backscratcher-connect` skill to check the route, deploy `backscratcher` and run `probe.sh`. At its last step ("Presenting the registration command"), choose this skill instead of MCP registration.
3. **Find the local backscratcher.** Use `backscratcher` on `PATH`, or the executable for this machine in `.agents/skills/backscratcher-connect/bin/` (`backscratcher-linux-amd64`, `backscratcher-darwin-arm64`, `backscratcher-windows-amd64.exe`, ...; check with `uname -sm` or `$env:PROCESSOR_ARCHITECTURE`). Below, `backscratcher` means that path.

## Start a session

The session command is the registration command of `backscratcher-connect` with `session start` in place of `bridge`. Bridge options (`--proxy`, `--forward-*`, `--remote-dns`, `--transfer-allow-path`, `--no-transfer`) go before `--`, target options after `--mcp`, as for `bridge`.

When the user has a connection profile for the target (`backscratcher profile list`; `backscratcher profile show NAME` prints it and the command line it stands for), start the session with `--profile NAME` in place of `-- COMMAND`:

```bash
backscratcher session start --detach --profile NAME
```

The profile supplies the bridge options and the target command with its target options. Command-line options follow the profile's options:

- A single-valued option on the command line overrides the profile's value.
- A repeatable option (such as `--forward-remote-allow-host`) combines both values.
- A `-- COMMAND` on the command line replaces the profile's command, and the profile's target options are not used.

Do not write passwords or other secrets in a profile.

Start it yourself in the background when the route needs no typing (key authentication, or passwords stored with `backscratcher ssh-pass`). This also works for a target started with `--confirm`; the user then answers in another terminal (see [Tools that need confirmation](#tools-that-need-confirmation)):

```bash
backscratcher session start --detach -- ssh -T -o BatchMode=yes hop1 ssh -T -o BatchMode=yes target /tmp/backscratcher-1000/backscratcher --mcp
```

When `--detach` finishes:

- On success, it prints the session state as one line of JSON (`name` is the session name; `state` is `connecting` or `ready`, and tools can be called only when it is `ready`).
- On failure, it prints the session log and exits with status `1`. A detached session cannot prompt for input, so it fails instead of waiting for a password.
- If the target has not connected within `--connect-timeout` (default `60s`), the session ends.
- While a session is `connecting`, `backscratcher call` and `backscratcher tools` fail immediately with exit status `4` (`is connecting to the target`): wait and retry, or check `backscratcher session status`.

A detached session writes its output to `NAME.log` in the session directory (the state JSON field `log` holds its absolute path):

- The file remains after the session ends. The next `--detach` with the same name renames `NAME.log` to `NAME.log.1` (keeping one previous log and replacing any older `NAME.log.1`) and creates a new `NAME.log`. If the rename fails, `NAME.log` is truncated and the session still starts.
- A foreground session has no log file and omits `log`.
- Run `backscratcher session logs` to inspect why a detached session ended (it works even after the session exits). Add `--session NAME` for a named session, `--previous` for `NAME.log.1`, and `--tail N` for the last N lines. `--follow` streams appended output and exits with status `0` after the session ends (immediately if it is not running); it cannot be used with `--previous`.

Ask the user to run it in their own terminal, without `--detach`, when:

- the route asks for a password or a second factor, or
- the target command has `--confirm` and the user prefers to answer in the terminal of the session: a foreground session asks there before such tools run. A detached session holds the call until the user answers with `backscratcher session approve` in another terminal.

```bash
backscratcher session start -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp --confirm destructive
```

The session prints `session "default" is ready` when it is connected. Then continue with the commands below. The session runs until the user presses Ctrl+C or you run `backscratcher session stop`.

For several targets, give each session a name with `--session NAME` on `session start` and select it with `--session NAME` (or `BACKSCRATCHER_SESSION=NAME`) in `call` and `tools`.

## Learn the tools

```bash
backscratcher tools                       # one line per tool
backscratcher tools --instructions        # target OS, shell, encodings, limits and enabled features
backscratcher tools --schema fs_read     # full description and input schema
backscratcher call help_get topic=commands
```

Read `--instructions` once per session: it says whether the target is Windows or Linux, which shell `exec_run` uses, and which features (transfer, port forwarding, proxy) are on.

For a read-only check, run `backscratcher tools` and `backscratcher call sys_get_info`. End a test session with `backscratcher session stop`. Use `backscratcher doctor --profile NAME` for an offline check. Adding `--connect` runs the configured startup actions.

## Call tools

The command and job examples require a target explicitly started with `--mcp --allow-write`. Check authorization first. Pass job IDs unchanged. For a transfer preview, `transfer_push dry_run=true` works on read-only targets when transfers are enabled. Check `failed` and `files` on the actual transfer. For scripts use `call TOOL --json-errors` and check `retry` before resubmitting. A disconnected request may already have run.

`TOOL` comes right after `call`; options and arguments follow.

```bash
backscratcher call exec_run command='ls -la /var/log'
backscratcher call fs_read path=/etc/hosts
backscratcher call exec_run argv=sh argv=-c argv='echo "$HOME"'   # arrays of strings: repeat the key
backscratcher call fs_write path=/tmp/app.conf content=@app.conf   # value from a local file
backscratcher call job_start command='make test' --quiet
```

- `KEY=VALUE` is converted to the type in the input schema (string, integer, number, `true`/`false`, JSON for arrays and objects). `KEY=@FILE` reads the value from a local file, and `KEY=@-` from standard input (one key per call, not with `--json -`); write `@@` for a value starting with `@`. The file must be UTF-8 text; send binary files with `transfer_push`, or as base64 with `content_encoding=base64`.
- When a value contains quotes that your shell would mangle (PowerShell commands, JSON, scripts), pass all arguments as JSON on standard input:

  ```bash
  backscratcher call exec_run --json - <<'EOF'
  {"command": "Get-ChildItem 'C:\\Program Files' | Select-Object -First 5", "shell": "powershell"}
  EOF
  ```

- The tool's JSON result is printed on one line to standard output, as an MCP client would receive it. Progress goes to standard error (`--quiet` hides it), and `--pretty` indents the JSON by 2 spaces.
- `--field KEY` prints only the top-level key `KEY` of the result: a string raw (with a trailing newline), or any other value as JSON (for example, `backscratcher call exec_run --field stdout command='uname -a'`). If the result has only text or lacks that key, the command exits with status `1` and lists the available keys on standard error.
- To query several targets in one command, repeat `--session NAME` (for example, `backscratcher call sys_get_info --session web --session db`; `--session=web,db` is treated as one name, not two). This is limited to read-only tools (annotation `readOnlyHint`) so a single command cannot modify many targets by mistake; run mutating tools against one session.
  - Output is a single JSON object keyed by session name (each value matches a single call's output, or `{"error": "..."}` if that session failed); `--pretty` indents all of it, and `--field KEY` applies to each value.
  - If the tool is missing in a session or is not read-only, nothing is called (exit status `2`). A missing session also calls nothing (exit status `4`). Any failure after the calls returns exit status `1`.
  - `backscratcher tools` accepts only one `--session`.
- Your shell tool has a time limit. For long-running commands, use `job_start` followed by `job_read` with `wait_sec` (and `until` for a pattern): it waits on the target, avoiding local `sleep` calls. Alternatively, pass `timeout_sec` to `exec_run` shorter than your shell's limit. If your shell kills `backscratcher call`, the call is cancelled on the target.
- Run one `backscratcher` command per shell call, without variables for the executable or other commands mixed in, so that permission rules for `backscratcher` match.
- `transfer_push` and `transfer_pull` copy files between this machine and the target without passing file contents through your context; local paths are relative to the directory where you run `backscratcher call`.

Table: Exit statuses

| Status | Meaning |
|---|---|
| `0` | Success (for `exec_run`, check `exit_code` in the JSON: a non-zero command exit is still a successful tool call) |
| `1` | Tool reported an error on standard error, or `--field` found no matching key |
| `2` | Wrong usage (unknown tool, or arguments that do not match the input schema: missing, wrong type, or unknown); the tool is not called and the message explains why |
| `4` | No session, or the session or target connection was lost |
| `5` | Interrupted |

Help (`--help`, or `help` after the command) prints to standard output with exit status `0`.

For shell completion, `backscratcher completion bash|zsh|fish|powershell` prints a completion script for the user's shell (for example, `source <(backscratcher completion bash)` in `~/.bashrc`). It completes subcommands, options, tool names, and `KEY=` argument keys without starting a session. Mention it to the user; do not load it yourself.

The other skills (`backscratcher-code-server`, `backscratcher-vscode-remote-ssh`, `backscratcher-coding-agents`) describe their steps with MCP tool names. Run each step as `backscratcher call TOOL` with the same arguments. Where they ask the user to add options to the registration, add them to `session start` instead (stop and start the session again).

## Set up a build environment

If a build fails because `cl`, `link`, `make`, or another toolchain command is not found, the toolchain's setup script has not been applied in this session. First check `backscratcher call sys_get_info` (`session_env`):

- `initializing`: a startup setup (`--init-command` after `--mcp` in `session start`) is still running.
- `failed`: the startup setup failed. Report the reason; `env_init` or `env_clear` recovers.
- `ready`: no startup setup is pending or failed.

If the needed environment is already initialized and sufficient, do not propose setup again. Otherwise propose `env_init` to the user, naming the shell and exact script, and run it only after they agree. Do not guess the script path. It runs the script once and keeps the resulting environment variables for every subsequent `exec_run` and `job_start`:

```bash
backscratcher call env_init --json - <<'EOF'
{"shell": "cmd", "command": "call \"C:\\Program Files (x86)\\Microsoft Visual Studio\\2022\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"", "timeout_sec": 120}
EOF
backscratcher call exec_run argv=cl argv=/nologo argv=hello.c cwd='C:\work'
backscratcher call env_clear
```

- Read `applied` in the result. `false` means nothing changed: read `exit_code`, `stdout` and `stderr`, fix the command and call again.
- The result lists variable names only. Use `backscratcher call sys_get_info` (`session_env`) to see what is set, and `exec_run` to read a value.
- The environment is shared by every `backscratcher call` of this session and ends with `backscratcher session stop`. Starting `session start` again gives an empty one, unless its target command has a startup option.
- To set the environment when the session starts, append the startup options to the target command. The quoting must survive every shell on the route; for example, with a POSIX login shell on the target:

  ```bash
  backscratcher session start --detach -- ssh -T target "/tmp/backscratcher-1000/backscratcher --mcp --allow-write --init-shell bash --init-command '. /opt/sdk/env.sh'"
  ```

  The first `exec_run` waits until the setup has finished. Do not put secrets in `--init-command`; it is visible in the target's process list.

## Tools that need confirmation

When the target was started with `--confirm`, the user must approve the calls of the tools it names. Never try to answer the confirmation yourself, never run `backscratcher session approve` yourself, and never remove `--confirm` from the target command. Tell the user which call needs approval. A declined call fails with exit status 1.

- Foreground session in a terminal: it asks there. Wait for the user to answer in that terminal.
- Detached session: it holds the call for up to 5 minutes. Ask the user to run `backscratcher session approve` (with `--session NAME` for a named session) in another terminal and answer there. If the call fails with "nobody answered within 5m0s", call the tool again once the user has started `approve`.
- "this tool needs the user's confirmation, but this session cannot ask": the session was started in the foreground without a terminal. Stop it, and ask the user to start it in their terminal, or start it with `--detach` and let the user answer with `backscratcher session approve`.

## Permissions

Each tool is a separate command prefix, so agent permission rules can allow tools one by one, for example in Claude Code:

```json
{"permissions": {"allow": ["Bash(backscratcher call fs_read:*)", "Bash(backscratcher call search_grep:*)", "Bash(backscratcher tools:*)"]}}
```

`env_init` runs an arbitrary command. Do not recommend broadly allowing `Bash(backscratcher call env_init:*)`; keep it subject to the user's explicit approval of the setup script and command.

Suggest such rules to the user if they want fewer prompts; do not edit permission settings yourself.

## End the session

```bash
backscratcher session stop                 # or: backscratcher session stop --session NAME
backscratcher session list                 # sessions still running
```

Stop the session when the work is done. Like an MCP session, it holds target resources only while connected: stopping it ends the commands and jobs it started on the target and closes its port forwards and proxy. If the session must stay up for a forward (for example code-server in the user's browser), tell the user that it is still running and how to stop it. `--idle-timeout 30m` on `session start` ends a session that no `backscratcher call` has used for that long.

## Troubleshooting

Table: Troubleshooting

| Symptom | Action |
|---|---|
| `no session "NAME" is running` (exit status 4) | Run `backscratcher session list`. Start the session, or pass the right `--session`. If the message names `backscratcher session logs`, run that command and read the log the last detached session left. |
| `session start --detach` prints a log and exits 1 | Read the log: it is the output of the route (ssh errors) and of the target. Check the route with `backscratcher-connect` (`remote.sh`, `probe.sh`). |
| A detached session ended later | Run `backscratcher session logs` (add `--session NAME`). Add `--previous` for the previous log, `NAME.log.1`. |
| `socket path ... is too long` | Set `BACKSCRATCHER_SESSION_DIR` to a short directory that only the user can access. |
| `... is accessible to other users` | The session directory must be private (mode 0700). Fix it as the message says or choose another directory with `BACKSCRATCHER_SESSION_DIR`. |

## Report

When you finish, tell the user which session you started (name, detached or foreground), whether it is still running, and how to stop it.
