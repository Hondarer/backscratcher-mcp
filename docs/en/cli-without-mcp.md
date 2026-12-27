# Using backscratcher from agents without MCP

> [!NOTE]
> This is a translation. The Japanese version [../ja/cli-without-mcp.md](../ja/cli-without-mcp.md) is authoritative; if the two differ, the Japanese version takes precedence.

This document explains how an agent that cannot register MCP servers uses the `backscratcher` tools through shell commands only.  
With `backscratcher session start` running on the local machine, the agent calls the same tools as through MCP (`exec_run`, `job_*`, `fs_*`, `transfer_*`, `forward_*` and so on) with `backscratcher call TOOL ...` and `backscratcher tools`.

```bash
backscratcher session start --detach -- ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
backscratcher tools
backscratcher call sys_get_info
backscratcher session stop
```

For examples with `exec_run` or jobs, open a separate session with `--allow-write` on the target only when authorized to run commands.

```bash
backscratcher session start --detach --session dev -- ssh -T target /tmp/backscratcher-1000/backscratcher --mcp --allow-write
backscratcher call exec_run --session dev command='uname -a'
backscratcher session stop --session dev
```

Use `backscratcher call sys_get_info --json-errors` for scripts. Check both the exit status and the [error classification](reference.md).

> [!IMPORTANT]
> Before using it, confirm that your organization's policy allows operating the target through shell commands. A rule that forbids MCP may mean "agents must not operate other machines" rather than just "no MCP servers". In that case this method also goes against the rule.

## Use cases

- When an organization policy or the agent's settings disable MCP server registration, but the agent can run shell commands
- When agents and scripts without MCP support use the `backscratcher` tools

Agents that cannot use a shell and can only read and write files are out of scope.

## Architecture

```mermaid
flowchart LR
    A["Agent<br/>(shell)"] -->|"backscratcher call / tools<br/>(one process per call)"| C["backscratcher call"]
    C -->|"Unix domain socket<br/>(MCP)"| S["backscratcher session<br/>(stays running locally)"]
    S -->|"stdio (one SSH connection)"| T["Target<br/>backscratcher --mcp"]
```

Figure: Session and CLI architecture

- **Session** (`backscratcher session start`): stays running on the local machine and keeps the connection to the target. It is the same relay as `backscratcher bridge`, so file transfers, port forwarding, the HTTP proxy through the client and remote DNS work the same way.
- **CLI** (`backscratcher call`, `backscratcher tools`): each time the agent runs one from the shell, it connects to the session through the socket, calls a tool once and exits.

Inside `backscratcher` (between the CLI and the session, and between the session and the target) the communication is MCP.  
The target runs the same `backscratcher --mcp` as with MCP registration.

When the session ends, the connection to the target closes.  
As with MCP registration, `backscratcher` on the target then ends the commands and jobs it started, its port forwards and its proxy, as far as possible ([Runs only while connected](user-guide.md#runs-only-while-connected)).

## Procedure

### Preparing the target

Deployment and route checks are the same as for MCP registration ([User Guide](user-guide.md)). With the `backscratcher-connect` skill, choose "use through shell commands" at the last step to continue with the `backscratcher-cli` skill.

Locally, use the executable for the local OS from `dist/` (`make dist`) or from the release archive.

### Starting a session

Take the `backscratcher bridge` registration command and replace `bridge` with `session start`. `bridge` options go before `--`, target options after `--mcp`.

To start it in the foreground (without `--detach`), run the following. The session occupies the terminal, and Ctrl+C ends it.

```bash
backscratcher session start -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
```

To start it detached, add `--detach`. The command prints the state as JSON and returns once connected.

```bash
backscratcher session start --detach -- ssh -T -o BatchMode=yes target /tmp/backscratcher-1000/backscratcher --mcp
```

Table: Forms of starting a session

| Form | When to use |
| --- | --- |
| Foreground | Routes that ask for an SSH password or a second factor in the terminal. Targets started with `--confirm` ([Tools that need confirmation](#tools-that-need-confirmation)) |
| `--detach` | Routes that connect with key authentication or with passwords stored by [`backscratcher ssh-pass`](ssh-password.md). The agent starts the session itself |

A detached session has no terminal, so it cannot ask for a password.  
If it fails to connect, `session start --detach` prints the session log to standard error and exits with code 1.

A detached session writes its output to `NAME.log` in the session directory.  
A foreground session does not create a log.  
`NAME.log` remains after the session ends.  
Starting the same name again with `session start --detach` renames the existing `NAME.log` to `NAME.log.1` and creates a new `NAME.log`.  
An older `NAME.log.1` is replaced, so one previous log is kept.  
If the rename fails, `NAME.log` is truncated and the session still starts.  
Read either file with `backscratcher session logs`.

Connecting to the target is limited by `--connect-timeout DURATION` (default `60s`, `0` for no limit).  
In the foreground and with `--detach` alike, a session that has not connected in time ends with `session "NAME" did not connect within DURATION`.  
The state of a session that is connecting is `connecting`.  
`backscratcher call` and `backscratcher tools` on a connecting session fail at once with `session "NAME" is connecting to the target` (exit code 4).  
`backscratcher session stop` also ends a connecting session, cancelling the connection.

With `--reconnect`, a session that loses the connection to the target after it was established starts `COMMAND` again.  
During that time `state` in `session status` is `reconnecting` and `call` fails with an error that contains `target disconnected; reconnecting`.  
For what returns and what does not (jobs), see [Reconnect](client.md#reconnect---reconnect).

The session records the operations it handles on this machine in the [local audit log](client.md#local-audit-log) (`--log-file`, `--no-log`).

Some agents use a shell that ends every process a command started when the command returns.  
A session that such an agent starts with `--detach` ends together with the command that started it.  
Codex in its sandbox (`workspace-write`) works this way.  
With such an agent, the user starts the session in their own terminal.

`session start` accepts `--profile NAME`.  
A profile that holds the `COMMAND` and the `bridge` options of a target saves repeating a long command ([Connection profiles](client.md#connection-profiles-profile)).  
With `--detach`, the detached session is started with the content the profile had when it was read.

### Listing the tools and how to use them

```bash
backscratcher tools                        # tool names and the first sentence of each description
backscratcher tools --instructions         # target OS, shell, encodings, limits and enabled features
backscratcher tools --schema fs_read      # full description and input schema (JSON)
backscratcher call help_get topic=commands # detailed help from the target
```

### Calling tools

Write the tool name right after `backscratcher call`, followed by options and arguments.

```bash
backscratcher call exec_run command='ls -la /var/log'
backscratcher call exec_run argv=sh argv=-c argv='echo "$HOME"'
backscratcher call fs_write path=/tmp/app.conf content=@app.conf
backscratcher call exec_run --json - <<'EOF'
{"command": "Get-ChildItem 'C:\\Program Files' | Select-Object -First 5", "shell": "powershell"}
EOF
```

Table: Passing arguments

| Form | Meaning |
| --- | --- |
| `KEY=VALUE` | Converted to the type in the input schema: strings as they are, integers, numbers and booleans (`true`, `false`) to their types, arrays and objects as JSON. For an array of strings, repeating the key adds one element each time |
| `KEY=@FILE` | The contents of a local file. If the key takes a string, the contents are used as they are; otherwise they are read as JSON. Write `@@` for a string that starts with `@` |
| `KEY=@-` | The contents of standard input, handled like `KEY=@FILE`. Only one key per call can use it, and it cannot be combined with `--json -`. Write `@./-` for a file named `-` |
| `KEY:=JSON` | The value is read as JSON and checked against the type in the input schema (array, object, number, integer, boolean, string). `KEY:=@FILE` and `KEY:=@-` also work. Mixing it with `KEY=VALUE` for the same key, or repeating `KEY:=` for the same key, is wrong usage |
| `--json FILE` | All arguments as a JSON object read from a file; `-` is standard input. `KEY=VALUE` takes precedence for the same key |

A file passed with `KEY=@FILE` must be UTF-8 text.  
A file that is not valid UTF-8 is refused as wrong usage (exit code 2) without sending anything.  
Send binary files with `transfer_push`, or pass them as base64 with `content_encoding=base64`.

Keys that are not in the input schema and values that cannot be converted fail without calling the tool (the message lists the valid keys).  
The arguments from `--json` and `KEY=VALUE` together are checked before sending against the whole input schema of the tool (required arguments, types, unknown keys and so on), with the same validator as the MCP server on the target (`github.com/google/jsonschema-go`).  
If they do not fit, the tool is not called; the reason goes to standard error and the exit code is 2.

JSON numbers are read as written, so integers are passed without losing digits.  
Pass values that contain quotes (PowerShell commands, JSON, scripts) as JSON on standard input with `--json -`, so that the quoting rules of the local shell do not break them.

Table: Options of backscratcher call

| Option | Meaning |
| --- | --- |
| `--session NAME` | The session to use. Defaults to the environment variable `BACKSCRATCHER_SESSION`, then `default`. Given more than once, it calls a read-only tool in several sessions ([Calling in several sessions](#calling-in-several-sessions)) |
| `--json FILE` | Read all arguments as a JSON object (`-` is standard input; see "Passing arguments" above) |
| `--quiet` | Do not print progress and log messages to standard error |
| `--pretty` | Print the JSON result indented by 2 spaces, without HTML escaping (as `tools --schema` does) |
| `--field KEY` | Print only the value of the top-level key `KEY` of the structured result. A string is printed as it is, without quotes, with a trailing newline added if missing. Other types are printed as JSON (indented when combined with `--pretty`) |

A structured result is printed to standard output as one line of JSON. A result with only text (such as that of `help_get`) is printed as it is.  
It is the same content an agent receives through MCP.  
Progress goes to standard error.

`--pretty` and `--field` change only the shape of the output.  
The call, the arguments passed with `--json`, and the progress and log output stay the same.

```bash
backscratcher call sys_get_info --pretty                # indented JSON
backscratcher call exec_run --field stdout command='uname -a'   # only the stdout string
backscratcher call fs_stat --field size path=/etc/hosts         # a number stays JSON
```

When the result has only text and no structured result, or has no key `KEY`, `--field` prints nothing and exits with status 1.  
The reason goes to standard error, and for a missing key it lists the top-level keys the result has.  
It is not a usage error (exit code 2), because it fails after the result was received.  
When the tool returns an error, `--field` is not used: the content goes to standard error and the exit status is 1, as usual.

Table: Exit codes of backscratcher call

| Exit code | Meaning |
| --- | --- |
| 0 | Success. For `exec_run`, the exit code of the command itself is `exit_code` in the result |
| 1 | The tool reported an error (printed to standard error). With `--field`: the result has only text, or has no such key |
| 2 | Wrong usage (including unknown tools and arguments that do not fit the input schema; the tool is not called) |
| 4 | No session to connect to, or the session or target connection was lost during the call |
| 5 | Interrupted (the call is cancelled on the target) |

- When `backscratcher call` is interrupted with Ctrl+C, or ended by the time limit of the agent's shell, the call is cancelled on the target too.
- For long work, use one of the following.
    - Start it with `job_start`, and wait on the target with `job_read` and its `wait_sec` (and `until`).
    - Give `exec_run` a `timeout_sec` shorter than the limit of the agent's shell.
- Several `backscratcher call` commands can run at the same time. Progress reaches only the `backscratcher call` that made the request.
- Local paths of `transfer_push` and `transfer_pull` are relative to the directory where `backscratcher call` runs.

### Kept tool list

The session keeps the tool list it got from the target (the result of `tools/list`) and answers the requests of `call` and `tools` from it.  
It asks the target again only for the first request after the list was dropped.  
The first list is fetched when the session connects to the target.  
The list is dropped, and fetched again by the next request, when:

- the target sends `notifications/tools/list_changed`, and
- the connection is re-established (`--reconnect`).

`call` and `tools` always go through a session (`--session NAME`, the environment variable `BACKSCRATCHER_SESSION`, or else `default`), so every call uses the kept list.  
The output of `call` and `tools` is the same whether the answer comes from the kept list or from the target.  
Only with `session start --verbose`, the session log (standard error of a foreground session, `NAME.log` with `--detach`) records whether the kept list was used, fetched again or dropped.

### Shell completion

`backscratcher completion bash|zsh|fish|powershell` prints the completion script of that shell to standard output.  
A missing or unknown shell is a usage error (exit code 2).  
The script is thin: the candidates come from the hidden subcommand `backscratcher __complete`.  
The candidates are:

Table: Completion candidates

| Position | Candidates |
| --- | --- |
| Subcommand | The names of the subcommands of `backscratcher`, and of child commands such as those of `session` |
| A word starting with `-` | The options of that subcommand (such as `--session`; the same options the help of the subcommand lists) |
| Right after `call`, arguments of `tools` | Tool names |
| After `call TOOL` | The argument keys of the tool (`KEY=`; keys already given are left out) |

The tool names and keys come from the tool list of the session that `call` would use, when it is running.  
That session is `--session NAME` on the command line, the environment variable `BACKSCRATCHER_SESSION`, or else `default`.  
When there are several `--session NAME`, the first one is used.  
When the session is not running or does not answer within 0.4 seconds, they come from the tool list built into `backscratcher` (the tools of every group and OS of the target, and the names of the tools that `bridge` adds).  
Completion never starts a session.  
When there are no candidates, the shell completes file names.

Load the script as follows.

Table: Loading the completion

| Shell | Procedure |
| --- | --- |
| bash | Add `source <(backscratcher completion bash)` to `~/.bashrc` |
| zsh | Add `source <(backscratcher completion zsh)` to `~/.zshrc`, after `compinit` |
| fish | Run `backscratcher completion fish > ~/.config/fish/completions/backscratcher.fish` once |
| PowerShell | Add `backscratcher completion powershell \| Out-String \| Invoke-Expression` to `$PROFILE` |

`backscratcher` must be on the `PATH`.  
The PowerShell completion works for `backscratcher` and `backscratcher.exe`.

### Setting up a build environment

To use environment variables from a setup script across multiple calls, run `env_init` in the same session after `backscratcher session start` and before building.  
From PowerShell, use `--json -` to pass JSON safely.

```powershell
@'
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","cwd":"C:\\src","timeout_sec":120}
'@ | backscratcher call env_init --json -
@'
{"argv":["cl","/nologo","example.c"]}
'@ | backscratcher call exec_run --json -
```

Calls using the same session name share the environment.  
On success, `env_init` replaces the previous environment; on failure it preserves the previous one.  
Use `backscratcher call env_clear` to clear it, and `backscratcher session stop` to end the connection and environment.

To import it when the session starts, add the [startup initialization](session-env.md#startup-initialization) options (`--init-shell`, `--init-command`) after `--mcp` in the target command of `session start`.  
The first `exec_run` waits for the initialization to finish.  
Quote the values of `--init-shell` and `--init-command` so that each stays one argument through every shell on the route.  
Instruct the agent to ask the user which script to run and not to guess its path.  
See [Session environment](session-env.md) for details.

### Several sessions

Give each target a name and select it with `--session` or `BACKSCRATCHER_SESSION`.

```bash
backscratcher session start --detach --session web -- ssh -T web /tmp/backscratcher-1000/backscratcher --mcp
backscratcher session start --detach --session db -- ssh -T db /tmp/backscratcher-1000/backscratcher --mcp
backscratcher call fs_read --session web path=/etc/hosts
BACKSCRATCHER_SESSION=db backscratcher call sys_get_info
```

Names consist of 1 to 32 letters, digits, `.`, `_` or `-`.

#### Calling in several sessions

`backscratcher call` accepts `--session NAME` more than once (`--session web --session db`).  
A comma-separated form such as `--session=web,db` is not accepted.  
It is taken as one name that contains a comma, and the exit code is 4 when no session has that name.  
When it is given more than once, repeating a name and an empty name are usage errors (exit code 2).

Only read-only tools (those whose `readOnlyHint` annotation is true, such as `sys_get_info`, `fs_read` and `job_read`) can be called in several sessions.  
A tool that writes or runs commands, called in many sessions at once, would change many targets at one time because of a wrong session name or wrong arguments.  
Reading is harmless to repeat, so it is the only kind that can be called across sessions.  
Call a tool that changes a target in one session.  
`--session` of `tools` stays single.

```bash
backscratcher call sys_get_info --session web --session db --pretty
backscratcher call fs_read --session web --session db --field content path=/etc/hosts
```

With two or more sessions, the command works in this order.

1. **Preparation**: Connecting to each session, looking up the tool, and converting and checking the arguments run in parallel.
2. **Checking the preparation**: If the tool is missing in any session, if its `readOnlyHint` is not true in any session, or if the arguments do not fit the input schema, the tool is called in no session and the command ends with a usage error (exit code 2).
3. **Calls**: After every session is ready, the tool is called in the sessions in parallel. A session that fails does not stop the calls in the others.
4. **Output**: The result is one JSON object keyed by session name, printed on one line to standard output (keys sorted by name). Each value is the JSON that a call in a single session prints. When the result has only text and no structured result, it is the text as a JSON string. A session that failed (tool errors included) has `{"error": "..."}`.

Parallel work, input and output, and the options are handled as follows.

- **Sessions handled at once**: At most 8, both in the preparation and in the calls. The others wait for a free slot.
- **Standard input**: Arguments read from standard input (`--json -`, `KEY=@-`) are read once and shared by all sessions.
- **Progress and logs**: The lines go to standard error with the session name in front (`[web] `).
- **`--pretty`**: Indents the whole object.
- **`--field KEY`**: Applies to each session's value. A string is put in as a JSON string, without an added newline. A session whose result has no such key gets `{"error": "..."}`.

Table: Exit codes of backscratcher call with several sessions

| Exit code | Meaning |
| --- | --- |
| 0 | Success in every session |
| 1 | Failure in any session (a tool error, a missing `--field` key, a failed call). The values of the sessions that succeeded are printed too |
| 2 | Wrong usage (a session without the tool, a tool that is not read-only, bad arguments). No session is called. When 2 and 4 occur together, the exit code is 2 |
| 4 | Any session is missing or cannot be connected. No session is called |
| 5 | Interrupted |

### Session state and ending a session

```bash
backscratcher session status [--session NAME]   # print the state as JSON
backscratcher session list                   # print one line of JSON per running session
backscratcher session stop [--session NAME]     # ask the session to end and wait until it has
backscratcher session logs [--session NAME] [--previous] [--tail N] [--follow]  # print a detached session's log as it was written
```

The fields of the state JSON are listed in the "Session state JSON" table under [Use from the shell](client.md#use-from-the-shell-session-call-tools) in the client subcommands reference.

`backscratcher session logs` prints a detached session's `NAME.log` to standard output, exactly as it was written.  
The session does not have to be running.  
`--previous` prints the previous log, `NAME.log.1`.  
When there is no such log, it prints `no log of session "NAME"` (`no previous log of session "NAME"` with `--previous`) to standard error and exits with code 1.  
Without `--session`, the name is chosen the same way as for `status` and `stop` (`BACKSCRATCHER_SESSION`, otherwise `default`).

`--tail N` prints only the last `N` lines of the log.  
Lines end with a newline (`\n`), and a last line without a newline counts as a line (as with `tail -n`).  
When the log has `N` lines or fewer, all of it is printed.  
`N` is an integer of 0 or more; a negative or non-integer value is a usage error (exit code 2).  
It can be combined with `--previous`.

`--follow` prints the log (the `--tail` part, if given) and then keeps printing what is appended.  
When the session ends, it prints the rest and exits with code 0.  
It judges the end the same way as `session status`, by querying the session's socket, and checks about every 200 ms together with reading appended data.  
When the session is not running, it prints the current log and exits with code 0 at once.  
When the state of the session cannot be checked (when `session status` fails), it prints that error to standard error and exits with code 1.  
Ctrl+C exits with code 5.  
`--tail 0 --follow` prints only what is appended.  
`--follow` cannot be combined with `--previous` (usage error, exit code 2).

Stop the session when the work is done. A session ends on any of the following:

- `backscratcher session stop`
- Ctrl+C in a foreground session, or SIGTERM
- With `--idle-timeout DURATION`, when no `backscratcher call` or other client has been connected for that long (port forwarding and proxy traffic do not count)
- Disconnection from the target (exit code 4)

## Tools that need confirmation

Tools that the target's `--confirm` requires the user to approve are handled as follows.

- A session started in the foreground, with a terminal on standard input and standard error, shows the question in that terminal. `y` (or `yes`) runs the tool; anything else declines it (`backscratcher call` exits with code 1). When the call is cancelled, the question is withdrawn.

  ```text
  [backscratcher session default] backscratcher on target: allow fs_remove with {"path":"/tmp/x"}?
  Allow? [y/N]:
  ```

- A foreground session without a terminal fails such tools without running them.
- A detached session holds the call of such a tool. The user runs `backscratcher session approve [--session NAME]` in another terminal, where the question appears with the same display as in a foreground session, and answers `y` or `n`.
- A held call is declined when nobody answers within 5 minutes, or when the call is cancelled. A question held before `approve` runs is shown when `approve` connects.
- `approve` exits with status 2 unless standard input and standard output are terminals. Only one `approve` runs at a time for a session.
- Answers are accepted only from the terminal of a foreground session, or from the terminal of `session approve` for a detached session. Answers sent from `backscratcher call` are not passed to the target.

The agent itself runs `backscratcher call`. If the CLI asked for confirmation, the agent could approve its own calls, so confirmation happens in the terminal the user watches.

## Agent permission settings

Because the tool name comes right after `backscratcher call`, agent permission rules can allow tools one by one. Example for Claude Code:

```json
{
  "permissions": {
    "allow": [
      "Bash(backscratcher call fs_read:*)",
      "Bash(backscratcher call search_grep:*)",
      "Bash(backscratcher tools:*)"
    ]
  }
}
```

Permission rules that match command names may not match when the agent puts the executable in a variable or combines several commands in one shell call. Ask the agent to run one `backscratcher` command per shell call.

## Where sessions are kept

The socket (`NAME.sock`), the state (`NAME.json`), the log of a detached session (`NAME.log`), the previous log (`NAME.log.1`) and the lock that keeps a name to one session (`NAME.lock`) are kept in the following directory.  
A session holds an exclusive lock on `NAME.lock` from start to end.  
Therefore, of two sessions with the same name started at once, one runs and the other ends with "already running".  
The OS releases the lock when the process ends, so nothing needs cleaning up after a crash (the `NAME.lock` file itself stays).  
The environment variable `BACKSCRATCHER_SESSION_DIR` changes it.

Table: Where sessions are kept

| OS | Directory |
| --- | --- |
| Linux | `$XDG_RUNTIME_DIR/backscratcher/sessions`. Without `XDG_RUNTIME_DIR`, `backscratcher-UID/sessions` in the temporary directory |
| macOS | `/tmp/backscratcher-UID/sessions`. With `XDG_RUNTIME_DIR`, the same as on Linux |
| Windows | `%LOCALAPPDATA%\backscratcher\sessions` |

- **Permissions at creation**: Only a directory that does not exist is created, so that only the current user can use it (mode 0700 on Linux and macOS, a protected DACL for the user alone on Windows).
- **Check of an existing directory**: An existing directory keeps its permissions, including one given by `BACKSCRATCHER_SESSION_DIR`. It is rejected, and not used, in either of these cases.
    - Another user owns it. On Windows, the owner must be the user or Administrators.
    - Other users can access it. On Windows, the DACL must allow nobody but the user, SYSTEM, Administrators and the creator owner.
- **Preparing an existing folder on Windows**: Remove the permissions it inherits for `Users`, `Authenticated Users` and the like (for example `icacls <folder> /inheritance:r /grant:r "%USERNAME%:(OI)(CI)F"`).
- Only the user's own processes can connect to the socket. Any process of the user can call the tools; that is the same reach as the user's own `ssh` to the target.
- The path of a Unix domain socket must be 103 bytes or shorter. Without `BACKSCRATCHER_SESSION_DIR`, a session whose path in the default directory is too long is kept in `/tmp/backscratcher-UID/sessions` instead. Its state and log files go there too, and the directory is checked as the default directory is. Windows has no switching, so a path that is too long is an error there.
- It is an error when the path is still too long in the fallback directory (`/tmp/backscratcher-UID/sessions`), or when it is too long in the directory that `BACKSCRATCHER_SESSION_DIR` gives. Set `BACKSCRATCHER_SESSION_DIR` to a shorter directory.

## Troubleshooting

Table: Troubleshooting

| Symptom | Action |
| --- | --- |
| `no session "NAME" is running` (exit code 4) | Check the running sessions with `backscratcher session list`, then start the session or pass the right `--session`. When `NAME.log` exists, the error message of `call`, `status`, `stop` and `tools` ends with `backscratcher session logs --session NAME`, the command that reads the log |
| `session start --detach` prints a log and exits with code 1 | The log is the output of the route (`ssh`) and of the target. Check the route and the deployment as in the [User Guide](user-guide.md) |
| A detached session ended later | Read it with `backscratcher session logs --session NAME`. The previous log is `--previous` |
| `this tool needs the user's confirmation, but this session cannot ask` | The target uses `--confirm`. The user starts the session in the foreground in a terminal, or starts it with `--detach` and runs `backscratcher session approve` in another terminal |
| `this tool needs the user's confirmation, but nobody answered within 5m0s` | `approve` did not answer in a detached session. The user runs `backscratcher session approve` in another terminal, then the agent calls the tool again |
| `socket path ... is too long` | The socket path is too long even in the fallback (`/tmp/backscratcher-UID/sessions`; on Windows, which has no fallback, in the default directory), or in the directory that `BACKSCRATCHER_SESSION_DIR` gives. Set `BACKSCRATCHER_SESSION_DIR` to a shorter directory |
| `... is accessible to other users` | Change the session directory to mode 0700 (on Windows, remove the permissions for other users), or choose another directory with `BACKSCRATCHER_SESSION_DIR` |

## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Single and multiple sessions with `--json-errors` | Verified | Automated tests (WSL, Oracle Linux 8.10, amd64, glibc 2.28, Go 1.27.5) |
| Argument conversion, starting a session, status, list and stop, rejecting a second session with the same name, cleaning up a leftover socket, checking directory permissions, `--idle-timeout`, `--detach` (including the log on failure), confirmation (approval, decline and withdrawal in the terminal, refusal without a terminal, not passing answers from clients), concurrent calls and progress routing, cancellation (interrupt and process end), target disconnection, `--finish-on-eof`, exit codes | Verified | Automated tests. CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) and Linux (WSL, Oracle Linux 8.10, go1.27.4, including `-race`) |
| `session logs` (the log after the session ends, `--previous`, `--tail` and `--follow`), renaming `NAME.log` to `NAME.log.1`, the hint on `call`, `status`, `stop` and `tools` for a session that is not running, and `log` in the state JSON | Verified | Automated tests (`internal/session`, `internal/cli`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) and Linux (WSL, amd64, Go 1.27.3, including `-race`) |
| Use by agents (no MCP, `backscratcher-cli` skill): starting with `--detach`, `tools`, `exec_run`, `fs_write` and `fs_read`, `job_start` and `job_read`, `transfer_push`, `session stop` | Verified | Local machine: Linux (WSL, Oracle Linux 8.10, OpenSSH 8.0p1); target: an Oracle Linux 10.2 container (Podman 4.9.4, OpenSSH 9.9p1, `ssh -T`). Claude Code 2.1.326, GitHub Copilot CLI 1.0.112, Codex CLI 0.169.0 (sandbox `workspace-write`; all steps in one shell call), Grok 1.0.77, each allowed to run `backscratcher` only; agy 1.5.10 (with `--dangerously-skip-permissions`, which skips all approvals) |
| Running the steps of the code-server, VS Code Remote - SSH and CLI coding agent skills with `backscratcher call` (including an HTTP request to the forwarded port, an `ssh` connection to the forwarded port, and the HTTP proxy through the client and remote DNS) | Verified | The Linux (WSL) machine and container above. Claude Code 2.1.326 (no MCP). code-server 4.144.0, VS Code Server 1.146.0, grok 1.0.77 |
| code-server in a browser, connecting from local VS Code, authentication and inference of CLI coding agents (when used from the shell) | Verified | Locally, only `session start` and `call` of backscratcher v20261208.1.0 on WSL2 (Oracle Linux 8.10), without MCP. The target was an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1, `ssh -T`). Through the local forward, code-server 4.144.0 showed in a browser on Windows 11 and a file edit was saved on the target. Remote - SSH in VS Code 1.149.0 connected to the sshd of the VS Code skill and its terminal worked. With the client HTTP proxy enabled, Copilot CLI 1.0.123 in the code-server terminal signed in and answered, and `proxy_status` recorded allowed destinations such as `api.github.com` |
| Confirmation in the terminal of a foreground session (approve and decline) | Verified | A pseudo-terminal on Linux (WSL), and interactive terminal input on Windows 11 Pro for Workstations (build 26300, PowerShell 7.7.0) |
| Input typed before the confirmation is shown is not treated as approval (Linux, macOS) | Verified | Automated test (pseudo-terminal). WSL2, CI `ubuntu-latest`, `macos-latest` (`macos-26-arm64`, arm64), and `macos-26-intel` (amd64 macOS) |
| The same (Windows) and declining with Enter alone | Verified | Interactive input on a real console of Windows 11 Pro for Workstations (10.0.26300.10075) (Windows PowerShell 5.1, and PowerShell 7.7.0 in Windows Terminal) |
| Windows as the local machine: `--detach` (used across shell calls of the agent), `tools`, `call` (PowerShell commands, `@FILE`, `--json -`, exit codes), `status`, `list` and `stop`, the ACL of the session directory, ending with Ctrl+C | Verified | Windows 11 Pro for Workstations (build 26300, amd64). Target: `backscratcher.exe --mcp` on the same machine |
| Windows as the local machine: refusing an existing folder owned by another account as `BACKSCRATCHER_SESSION_DIR` (without changing it), and accepting a folder owned by Administrators | Verified | Automated tests (`internal/ownerdir`). They need the right to set an owner (`SeRestorePrivilege`) and are skipped without it. CI (GitHub Actions `windows-latest`, Windows Server 2025) and an elevated administrator session on a Windows 11 (build 26300.9974, amd64) virtual machine |
| A target reached over ssh from a Windows machine: starting with `--detach`, `tools`, `call` (`exec_run`, `fs_write` with an `@FILE` containing Japanese, `fs_read`), `status`, `stop`, and `call` after the default 60-second `--connect-timeout` has passed | Verified | Local machine: Windows 11 Pro for Workstations (10.0.26300.10075, amd64, PowerShell 7.7.0, OpenSSH 10.6p1 of Git for Windows). Target: an Oracle Linux 10.2 container (Podman 4.9.4, OpenSSH 9.9p1, `ssh -T`, key authentication) |
| macOS as the local machine (other than automated tests) | Unverified | None |
| `call --pretty` and `call --field` (string, number, object, a missing key, a text-only result, a tool error) | Verified | Automated tests (`internal/cli`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS), Go 1.27.5) |
| Kept `tools/list` (no request to the target for the second query, fetching again after `list_changed` and after a reconnect, the `--verbose` log) | Verified | Automated tests (`internal/session`, including `-race`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS), Go 1.27.5) |
| Completion (`completion`, `__complete`): computing the candidates (subcommands, options, tool names, keys, the list of a running session, the switch to the built-in list) and the output of the scripts (golden files) | Verified | Automated tests (`internal/cli`, `cmd/backscratcher`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS), Go 1.27.5) |
| Loading the bash completion and its candidates | Verified | In CI on `ubuntu-latest` and `ubuntu-24.04-arm` (arm64 Linux), `macos-latest` (`macos-26-arm64`, arm64) and `macos-26-intel` (amd64 macOS; the default bash 3.2), and Git Bash on `windows-latest` (Windows Server 2025), the script `scripts/check-completion.sh` loads it and checks the candidates (the `ok   completion bash` lines in the log). The step fails when bash is missing and is listed in the environment variable `BACKSCRATCHER_COMPLETION_REQUIRE`. Also checked on Linux (WSL, Oracle Linux 8.10, amd64, bash 4.4.20) |
| Loading the PowerShell completion and its candidates | Verified | In CI on `windows-latest` (Windows Server 2025), PowerShell 7 and Windows PowerShell 5.1 load it and check the candidates with the script `scripts/check-completion.ps1` (the `ok   completion powershell` lines in the log). Also checked with PowerShell 7.6.6 on Linux (WSL, Oracle Linux 8.10, amd64) |
| Loading the zsh completion and its candidates | Verified | In CI on `ubuntu-latest` and `ubuntu-24.04-arm` (arm64 Linux; zsh installed with `apt-get`) and `macos-latest` (`macos-26-arm64`, arm64) and `macos-26-intel` (amd64 macOS; the macOS zsh), the script `scripts/check-completion.sh` checks it (the `ok   completion zsh` lines in the log). The step fails when zsh is missing and is listed in `BACKSCRATCHER_COMPLETION_REQUIRE` |
| Loading the fish completion and its candidates | Verified | In CI on `ubuntu-latest` and `ubuntu-24.04-arm` (arm64 Linux; fish installed with `apt-get`), the script `scripts/check-completion.sh` checks it (the `ok   completion fish` lines in the log). The step fails when fish is missing and is listed in `BACKSCRATCHER_COMPLETION_REQUIRE` |
| The fish completion on macOS, the zsh and fish completions on Windows | Unverified | None |
| `call` with several `--session` (the shape of the result of two sessions, a failure in one session, `--pretty`, `--field`, shared standard input, exit code 2 without calling when the tool is missing in a session or is not read-only, exit code 4 for a missing session, repeated and empty names, completion using the first `--session`) | Verified | Automated tests (`internal/cli`, including `-race`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS), Go 1.27.5). The targets are a small MCP server with read-only tools and a tool that writes |
| `call` with several `--session`: real remote targets over SSH, and several `--session` in the completion of each shell | Unverified | None |
| Default name of `session start` (`BACKSCRATCHER_SESSION`); `KEY:=JSON` in `call` (types, type mismatches, `@FILE`, `@-`, the mixing error and the note) | Verified | Automated tests (`internal/session`, `internal/cli`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS), Go 1.27.5) |
| Switching to a short directory for long socket paths, the errors when the path is still too long in the fallback or is too long in the directory that `BACKSCRATCHER_SESSION_DIR` gives, and `session list` looking at both directories | Verified | Automated tests (`internal/session`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS), Go 1.27.5) |
| `session approve`: approval, decline, the timeout (shortened in tests), call cancellation, a second `approve` (pseudo-terminal) | Verified | Automated tests (`internal/session`; the pseudo-terminal comes from `internal/pty`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS), Go 1.27.5) |
| `session approve`: exit status 2 without a terminal | Verified | Automated tests (`internal/session`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS), Go 1.27.5) |
| Interactive `session approve` on Windows (including ConPTY) | Unverified | None (the pseudo-terminal tests are skipped on Windows) |
| Exit codes of errors of `session start --profile` (a name that does not exist, an unknown key) | Verified | Automated test (`cmd/backscratcher`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest`, `macos-26-intel`, Go 1.27.5) |
| Starting a session with `session start --detach --profile` and using it from an agent | Unverified | None |

## Limitations

- Agents that cannot use a shell are out of scope.
- In `session start --profile`, the `bridge` of the profile holds `bridge` options. Session options such as `--session` and `--detach` go on the command line.
- `backscratcher` communicates over MCP internally. It cannot be used where MCP communication itself is forbidden.
- Tools that need confirmation work only in the terminal of a foreground session, or with `session approve` in another terminal for a detached session. The terminal check of `approve` keeps an agent's `call` from approving by mistake. It does not stop a program that fakes a terminal, or one that connects to the socket itself and sends the `approve` request.
- A detached session keeps the confirmation questions in its own process. When the session ends, calls that are waiting fail.
- `session approve` cannot be used with a foreground session, which asks in its own terminal.
- Windows has no switching for long socket paths. A path longer than 103 bytes is an error, so set `BACKSCRATCHER_SESSION_DIR` to a shorter directory.
- The type check of `KEY:=JSON` looks only at the `type` of the input schema. Other constraints (`enum` and the like) are checked by the validation against the whole input schema before the call.
- Confirmation (`--confirm`) covers operations that go through `backscratcher`. It does not stop an agent with a shell from operating the target directly with `ssh` (the same applies with MCP registration).
- A detached session cannot use interactive authentication (typing a password, a second factor).
- The session environment is shared by all callers in a session and is not isolated per caller.
- `backscratcher session logs` prints the log exactly as it was written. One previous log (`NAME.log.1`) is kept.
- `call` in several sessions handles read-only tools only. More than 8 sessions are processed 8 at a time. The keys of the result are sorted by name, not in the order given. A failure in one session does not cancel the calls in the others. `tools` handles one session only.
- `--field` handles only top-level keys of the structured result. A nested key cannot be given.
- Only the result of `tools/list` is kept. Results of tool calls are not kept. A reconnect ends when the target's tool list differs from before.
- The bash completion script splits the line into words on white space. A quoted word that contains a space is not treated as one word.
- The completion does not support `cmd.exe`. It offers no candidates for the value of `--session` or for file names, and the shell completes file names when there are no candidates.
- The built-in tool list of the completion has only the names of the tools that `bridge` adds, not their argument keys. When no session is running, it offers the names of all tools, even if the target limits them with `--tools`.
