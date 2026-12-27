# backscratcher Development Guide

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/development.md](../ja/development.md)) is the single source of truth (SSOT) and takes precedence if they differ.

This guide covers building `backscratcher`, the source layout, design rules, adding tools, testing, and releases.

## Development environment

Table: Development environment

| Item | Requirement |
|---|---|
| Go | 1.26 or later (`go` directive in `go.mod`). The version used to build is the `toolchain` line ([Dependencies](#dependencies)) |
| make | GNU make. On Windows, `sh` (Git for Windows or MSYS2) must be on PATH (the `Makefile` recipes assume a POSIX shell; without `sh`, GNU make falls back to cmd.exe and `make build` and others fail) |
| Optional | bash (the shell completion check), node (skill Node.js tests), shellcheck (static check of skill shell scripts), and python3 and ruff (checks of the Python scripts and the version range table test). `make check` skips a check when its tool is missing. govulncheck needs no separate install, as it runs with `go tool govulncheck` from the `tool` directive in `go.mod` |
| OS | Linux, macOS, or Windows (cross-compilation builds all targets on a single machine) |

Builds have no external C library dependencies and are always statically linked with `CGO_ENABLED=0`.

## Building

Table: make targets

| Command | Description |
|---|---|
| `make` | Runs `vet`, `test`, and `build` in order |
| `make build` | Builds `dist/backscratcher` for the host OS and architecture |
| `make dist` | Builds the six distribution binaries (`dist/backscratcher-{linux,windows,darwin}-{amd64,arm64}[.exe]`) and copies them to `bin/` of the `backscratcher-connect` skill (macOS binaries are for local `backscratcher bridge` only) |
| `make size` | Builds the linux/amd64 binary `dist/backscratcher-linux-amd64` with the release flags (`CGO_ENABLED=0`, `-trimpath`, `-ldflags "-s -w"`), prints its size, then builds an unstripped binary (in `dist/size/`) and prints a table of the symbol size per module aggregated with `go tool nm -size` ([Binary size](#binary-size)) |
| `make dns-lib` | Builds the remote DNS adapter `dist/libbackscratcher_dns-linux-<arch>.so` for the host architecture (Linux only; fails if it requires glibc symbols newer than 2.17) |
| `make release` | Builds Release archives in `dist/release/` ([Releases](#releases)) |
| `make check` | Runs the checks shared with the Linux jobs of CI ([Checks run by make check](#checks-run-by-make-check)) |
| `make test` | Runs tests across all packages |
| `make test-race` | Runs tests across all packages with the race detector (`go test -race`) |
| `make cover` | Runs tests across all packages with `go test -coverprofile=dist/coverage.out`, writes a Markdown table of statement coverage per package and in total to `dist/coverage.md`, and prints it. Package rates are weighted by statements (the same as the `coverage:` line of `go test`); the total is the `total:` line of `go tool cover -func`. There is no minimum rate |
| `make vet` | Runs `go vet` for Linux, Windows, and macOS (`make vet-cross` runs only Windows and macOS) |
| `make clean` | Removes `dist/` and the skill's `bin/` |

The version is embedded from `git describe --tags --always --dirty` (`dev` when Git metadata is unavailable).  
To specify a version explicitly, run `make dist VERSION=v20261202.0.0`.

### Checks run by make check

`make check` runs every target in the following table. Each target can also be run individually.

Table: Checks run by make check

| Target | Check |
|---|---|
| `check-modes` | Skill script modes |
| `check-encoding` | Text encoding |
| `check-gofmt` | `gofmt -l` |
| `vet` | Same as `make vet` |
| `test` | Same as `make test` |
| `test-race` | Same as `make test-race` |
| `check-node` | Skill Node.js tests |
| `check-shellcheck` | `shellcheck` |
| `check-python` | The Python script checks (`python3 -m py_compile` and `ruff check`) |
| `check-engine-range` | The version range table test (`engine-range.test.py`) |
| `check-completion` | The shell completion check (`scripts/check-completion.sh`; zsh and fish only when they are installed) |
| `check-vulncheck` | `govulncheck` (`go tool govulncheck ./...`) |

When bash, node, shellcheck, python3, or ruff is missing, it prints that the check was skipped and continues (all of them are required in CI). Of the checks that the Linux jobs of CI run, it does not include the coverage measurement (`make cover`), the container-based skill tests, and the `sudo` tests.

### Binary size

`make size` prints the size of the release binary and a breakdown, without external tools.

1. It builds the linux/amd64 binary with the release flags into `dist/backscratcher-linux-amd64` and prints its size in bytes.
2. It builds the same binary without stripping (no `-s -w`) into `dist/size/`, because the release binary has no symbols to aggregate.
3. It maps packages to modules with `go list -deps`, sums the symbols of `go tool nm -size` per module, and prints a table, largest first. The standard library is one line. Symbols that belong to no package (runtime tables, type data) are collected in `(other)`. Zero-initialized data (`nm` types `B` and `b`), which takes no space in the file, is not counted.

The total of the table is smaller than the binary, because areas that no symbol covers, such as the function table (`pclntab`), remain.

Measured values (`make size`, Go 1.27.5, a linux/amd64 build on a Linux x86_64 host):

Table: Symbol size per module (top 8; the whole release binary is about 22.6 MB)

| Module | Symbol size (bytes) |
| --- | ---: |
| Standard library | 4,787,244 |
| `modernc.org/sqlite` v1.64.0 | 2,009,473 |
| This project | 1,740,553 |
| `(other)` | 1,640,913 |
| `golang.org/x/text` v0.45.0 | 795,289 |
| `github.com/modelcontextprotocol/go-sdk` v1.9.0 | 630,583 |
| `github.com/itchyny/gojq` v0.12.21 | 486,680 |
| `github.com/klauspost/compress` v1.21.0 | 151,275 |
| Total of symbols | 13,154,003 |

#### Decision on reducing the size

The distribution stays a single binary with all features. No lightweight edition and no executable compression are provided.

- The largest external module is `modernc.org/sqlite` (the `sqlite_query` tool), about 15% of the symbol size. The next ones, `golang.org/x/text` (character encoding conversion), `gojq` (the `data_query` tool) and `klauspost/compress` (channel compression, and reading compressed files), add about 11% together. The standard library and this project's own code make up about half, so removing one feature saves 2 MB at most.
- Removing a feature makes its tools unavailable on the target. It adds combinations of editions (full and lightweight) per target, complicates keeping the bridge and the target on the same release ([Updating](operations.md#updating)), and adds binaries to the `bin/` that `backscratcher-connect` distributes.
- An update transfers one binary, and `deploy.sh` skips the transfer when the target already has the same binary, so the size is rarely a burden in operation.

## Source layout

The following list is an excerpt. For `internal/tools/`, it names only the files that implement tools and the main shared code.

```text
cmd/backscratcher/        Entry point (early handling of the group watcher, the watcher that cleans up remote-dns settings, the sudo and SSH askpass, the environment writer and the ssh and scp names, dispatch by the subcommand table (root()), --mcp flag parsing, audit log init, stdio server startup)
internal/sessionenv/   Capturing setup command environment diffs, snapshots, and storing the session environment and startup initialization state
internal/server/       MCP server construction (policy resolution, passing runtime components (Session), tool registration, initialization guidance)
internal/policy/       Policy parsing and checks (tool selection, allowed paths, allowed/denied commands, destination hosts, env var filtering, confirmation, redaction), remote forward listen port ranges
internal/tools/        Tool implementations
  tools.go             Tool groups, registration, and common wrapper for policy checks, confirmation, redaction, and audit logging
  args.go              Shared argument handling (charsets, text / base64, until, output limits)
  policy.go            Per-input path extraction (PathArgs), confirmation (multi round-trip), redaction
  progress.go          Progress notifications
  ansi.go              Terminal output cleanup (escape sequence stripping and CR handling)
  help.go              help_get tool, help resources, and initialize instructions generation
  help/*.md            Help topic content (embedded in the binary)
  exec.go              exec_run, job_*
  env.go               env_init, env_clear, startup initialization (RunStartupInit) and waiting
  files.go             fs_list, fs_stat, fs_chmod
  files_read.go        fs_read
  files_write.go       fs_write
  edit.go              fs_edit
  diff.go              fs_diff
  archive.go           archive_list, archive_read
  batch.go             batch_call
  data_query.go        data_query (jq queries)
  sqlite_query.go      sqlite_query (read-only SQLite)
  fs_du*.go            fs_du (OS-specific stat reading)
  fsops.go             fs_mkdir, fs_move, fs_copy, fs_symlink, fs_remove
  search.go            registration of the search tools, directory walking and exclusion
  search_grep.go       search_grep
  search_find.go       search_find
  search_manifest.go   fs_manifest
  glob.go              Glob matching (**, {a,b})
  system.go            exec_sudo, sys_get_info, proc_list
  processes_*.go       OS-specific proc_list implementations (/proc, Windows API)
  net*.go              net_request_http, net_exchange, net_check, net_list_listeners, net_list_interfaces, net_list_connections, net_get_config
  listen_*.go          OS-specific net_list_listeners implementations (/proc/net, netstat)
  admin.go             Input/output types and shared logic for proc_kill, svc_*, log_query, disk_list
  admin_*.go           OS-specific administration (systemd / journald, Service Control Manager / Event Log)
  registry*.go         reg_read, reg_write, reg_delete (Windows)
  log_*.go             log_read_file
  container*.go        container_list, container_logs
  sched*.go            sched_list
  proc_inspect*.go     proc_inspect
  register_sysinfo.go  registration of net_list_connections, net_get_config, proc_inspect
internal/bridge/       backscratcher bridge (local relay (Relay: one target shared by several clients), transfer_push, transfer_pull, proxy and forward tools, dns_status)
internal/session/      backscratcher session (resident relay, Unix domain socket, detaching, confirmation in the terminal, status, stop, list)
internal/cli/          backscratcher call and backscratcher tools (argument conversion by the input schema, output)
internal/cmdline/      Command-line conventions (exit codes, subcommand tables and help, option parsing)
internal/doclinks/     Check of the links and code fences of the documents (tests only; backscratcher does not use it)
internal/skilllib/     Check that the skills' copies of the shared shell helpers match the source (tests only; backscratcher does not use it)
internal/ownerdir/     Creating, restricting and checking directories and files for the current user (session sockets, proxy URL file, ssh-pass store, password files)
internal/channel/      Multiplexed channel over SSH stdio (feature negotiation, bidirectional streams, flow control) and parts shared by the features on top of it (answering and relaying connections, connection events and IDs, counting open connections, failure classification and reasons, connection limits, status-tool history and output types)
internal/clientproxy/  HTTP proxy through the client (bridge-side destination checks and connections from the bridge, target-side authenticated proxy)
internal/forward/      Port forwarding (persistent forward syntax, bridge listeners, SOCKS5 and forward_*, target-side connections and listeners)
internal/routeproxy/   backscratcher connect (ProxyCommand for the SSH route proxy: CONNECT with Basic authentication)
internal/sshpass/      backscratcher ssh-pass, backscratcher ssh and scp (also as links named ssh and scp), and SSH_ASKPASS answers (storage, prompt matching, rejection detection)
internal/remotedns/    Name resolution through the client (bridge-side resolver, target-side UNIX socket listener and adapter placement, loopback DNS server)
  assets/preload.c     LD_PRELOAD remote DNS adapter (source for libbackscratcher_dns-linux-<arch>.so)
internal/proc/         Child process spawning (Command and Run for target tools, Local for local processes), the shell table (shells.go) and OS shell execution, process tree termination, signal delivery, liveness checks
  proc_unix.go         Linux (process groups, SIGKILL, signal name table)
  proc_windows.go      Windows (cmd command lines, tree termination with TerminateProcess)
  groups*.go           Record of the started process groups and sessions, and killing what is left in them
  groupwatch_*.go      Group watcher, the process that ends the recorded groups when backscratcher ends abruptly (Linux)
internal/pty/          Pseudo-terminals (creack/pty on Linux, ConPTY API on Windows)
internal/jobs/         Background job management (pipes/PTYs, signals, pruning finished jobs)
internal/term/         Local terminal (terminal detection, discarding typed-ahead input, line and password prompts with echo off)
internal/limit/        Output size limits (head/tail Buffer, offset-addressable Ring)
internal/textenc/      Character encoding conversion (name resolution, detection, whole-text and per-line decoding (DecodeWhole, Lines), I/O conversion, OS default encodings)
  system_unix.go       Linux (detected from locale environment variables)
  system_windows.go    Windows (GetOEMCP, GetACP)
internal/audit/        Audit log (JSON Lines)
internal/config/       Startup option values and defaults (no components created at runtime)
internal/askpass/      Askpass helper that passes the exec_sudo password to sudo -A
internal/wire/         Names and transfer payloads shared by the bridge and target tools
internal/bytesize/     Byte count formatting for people (shared by the target tools and bridge)
internal/transfer/     File transfers between bridge and the target (over channel streams, with checking and resuming)
internal/profile/      Reading connection profiles and expanding them into command-line arguments
internal/argsb64/      Conversion between the target's startup options and the value of --args-b64
internal/fswalk/       Directory walking (a root that links to a directory is followed)
internal/diskfree/     Free space of a file system
internal/procfs/       Reading process information from Linux /proc
internal/testutil/     Test helpers shared across packages
internal/version/      Version metadata
.agents/skills/backscratcher-connect/
                       Skill for binary deployment and startup verification (bin/ is generated by make dist and ignored by Git)
.agents/skills/backscratcher-cli/
                       Skill operating a target through backscratcher session, tools and call where MCP is unavailable
.agents/skills/backscratcher-code-server/
                       Skill for injecting code-server into a target (packages/ is fetched by download and ignored by Git)
.agents/skills/backscratcher-vscode-remote-ssh/
                       Skill for connecting VS Code Remote - SSH to a target (packages/ is fetched by fetch and ignored by Git)
.agents/skills/backscratcher-coding-agents/
                       Skill for deploying and validating CLI coding agents on a target
docs/ja/               Japanese documentation (SSOT)
docs/en/               English documentation (translations of docs/ja/)
```

## Design rules

Follow these rules when modifying the codebase.

- **Never write to standard output**: With `--mcp` and `bridge`, standard output is reserved for MCP JSON-RPC messages (local subcommands such as `session`, `call` and `tools` print their results to standard output). Write diagnostic logs to standard error (`log` package) and operation records to the `audit` package. The session-environment writer also emits nothing on standard output; it does not use the MCP transport to carry environment variables, and instead writes to owner-only temporary files.
- **Follow the command-line conventions of `cmdline`**: Register subcommands in the table of `cmd/backscratcher/main.go` (`root()`) and child commands in a `cmdline.Group` of their package, each with a name, a function and a one-line summary. Entry functions have the form `func(args []string, io cmdline.IO) int` and parse their arguments with `cmdline.Flags` (`ssh`, `scp` and `connect` parse their own, because their arguments follow external commands).
    - Explicit help (`help`, `-h`, `--help`) and the version go to standard output with exit code 0; a usage error prints a one-line error and a short usage to standard error with exit code 2.
    - Use only the exit codes defined in `cmdline`: 0 success, 1 failure while running, 2 wrong usage, 4 no session or the connection was lost, 5 interrupted. Non-zero values stay within 1 to 125, and 3 is not used because Windows `abort()` uses it. The exception is the `ssh` and `scp` wrappers, which return the exit code of `ssh` and `scp` and exit with 255, as `ssh` does, when the wrapper itself fails. A code with a new meaning is added to this set before it is used.
- **Start child processes through `proc`**: Do not call `exec.Command` directly.
    - Processes started on the target for a tool (whose output is collected) use `proc.Command` or `proc.Run` and do not inherit standard I/O; these put the child in its own process group, filter the environment and bound the output.
    - Processes started on the local machine (`ssh` from `bridge`, the `session` background process, the `sshpass` wrappers) use `proc.Local`, which keeps the child in this process group and passes on standard I/O so that the child can ask for a password on the terminal. Callers that read the output or use pipes replace those fields before starting it.
- **One list of shells**: The supported shells and their family (POSIX, cmd, PowerShell) are written only in the per-OS tables of `internal/proc/shells.go`. Launch arguments, environment capture, validation (`proc.CheckShell`, `proc.CheckWindowsShell`), error messages and the descriptions of tool arguments and flags come from the tables. In a tool argument description, `{shells}` is replaced with the table's shells at registration.
- **Numeric argument ranges**: A numeric argument of a tool treats a value above its cap and a negative value as input errors; it never lowers the value to the cap silently.
    - The error messages are `<arg> must be at most <cap>: <value>` and `<arg> must not be negative: <value>`. An argument whose cap comes from a server setting also names the setting in the message (`timeout_sec must be at most 1800 (--max-timeout): 3600`).
    - `0` is the same as omitting the argument and uses the default. Only the `offset` of `fs_read` and `job_read` takes a negative value.
    - The check runs before any side effect, such as resizing a terminal or sending input, using the helpers in `internal/tools/args.go`. Time arguments are checked with `config.Config.TimeoutArg`, which compares in the unit of the argument before converting to `time.Duration` and so cannot overflow.
    - Give a new numeric argument a cap, check it the same way, and state the cap and "larger values are an error" in its `jsonschema` description.
- **Enforce output size limits**: Cap tool output around `--max-output` using the `limit` package or entry count limits, and indicate truncation via fields such as `truncated`.
- **Redact sensitive arguments in audit logs**: For arguments that must not be logged in full (such as written file content or standard input), implement `AuditArgs() any` (`audit.Redactor`) on the input type.
- **Convert encodings inside tools**: Tool inputs and outputs are always UTF-8. Use the `textenc` package for target encoding conversion and `textenc.ParseAuto` (arguments that allow detection) or `textenc.ParseFixed` (arguments with a default encoding) for encoding arguments, and avoid splitting multibyte characters across chunk boundaries.
- **Reuse shared helpers**: Do not reimplement the same processing in each tool. Use the following.
    - Argument handling: `internal/tools/args.go` (`readCharset`, `writeCharset`, `decodeData`, `compileUntil`, and `boundedArg`, `checkArg` and `nonNegativeArg` for numeric ranges)
    - Fitting listings and search results into the output limit with a continuation offset: `pager` (`internal/tools/pager.go`)
    - BOM and UTF-16 detection: `textenc.Choice.Detect`
    - Decoding non-UTF-8 data: `Encoding.DecodeUnlessUTF8`
    - Output redaction and masking the proxy credential: `d.redact` and `d.mask`
    - Process liveness: `proc.Alive`
- **Separate settings from runtime components**: `config.Config` holds startup option values only. Components created at runtime (the target side of the client proxy, port forwarding, and remote DNS) reach `tools.Deps` through `server.Session`. Build the policy once with `server.NewPolicy` and share it between the tools and port forwarding.
- **Keep the bridge independent of the target tools**: `internal/bridge` does not import `internal/tools`. The client name, transfer chunk size and manifest types both use live in `internal/wire`.
- **Avoid flag parameters in APIs**: Do not add bool parameters that switch behavior. Split the function (`CheckRead` and `CheckWrite`, `Signal` and `SignalGroup`, `ParseAuto` and `ParseFixed`) or take a struct with named fields (`forward.TargetOptions`, `policy.Tool`).
- **Use consistent names**: Name variables, output fields, and identifiers as follows.
    - Name error variables `err` and options struct parameters `opt`, and do not name variables after builtins (`max`, `min`, ...).
    - Use the same name for the same kind of value (`connID` for connection IDs, `conn` for a `*channel.Conn`), and write HTTP statuses with the `net/http` constants.
    - In output fields, call the outcome of one attempt (connection events, per-file transfer results) `result` and an ongoing condition (session, process, service) `state`. `status` is reserved for job status snapshots and HTTP status codes.
    - Do not export identifiers that are not used outside their package.
- **Connection events and connection limits**: Features that carry connections over the channel (the HTTP proxy, port forwarding and remote-dns) use the shared parts of `internal/channel`.
    - Status tool events are `channel.ConnEvent`. The rule is "one event per connection attempt, established (`allowed`) or failed (`denied`, `failed`), and one more for an established connection when it ends (`closed`)"; `connection_id` comes from one counter per session, and `side` is where a denial or failure was decided.
    - An established connection is counted in a `channel.Traffic` (`RelayOptions.Traffic` of `channel.Relay`, with atomic additions that add no lock to the relay path), listed in the status tool's `connections` through a `channel.OpenTable` while it is open, and recorded with the event of `Traffic.Close` when it ends. The end reason is the return value of `channel.Relay`; for a connection closed at the end that runs the relay it is `""`, and the feature that calls `channel.Relay` (the HTTP proxy or port forwarding) decides between `forward closed` and `session ended`.
    - Failures are classified by `channel.DialCode` and `channel.ListenCode`, and listeners are bounded by `channel.Limiter` (`channel.MaxStreams` = 64 for `remote-dns`, and `channel.NewLimiterMax(channel.MaxNonDNSStreams, ...)` = 56 for the HTTP proxy and port forwarding). The feature that creates the `Limiter` (the HTTP proxy, port forwarding, or remote-dns) passes the function that records a refusal at the limit. `reason` strings are fixed and are not altered.
- **Name options by one rule**: An option holding destination or port rules is `<feature>-<direction>-allow-<object>` (`--forward-local-allow-host`, `--forward-remote-allow-port`, `--transfer-allow-path`), and a switch that permits a feature on the target is `--permit-<feature>` (`--permit-proxy`, `--permit-forward-local`). Output fields follow the option names (`permit_forward_local`, `local_allow_hosts`). Destination rules, in options and tool arguments alike, are parsed by `policy.ParseHostRules`, which takes a host glob or CIDR with an optional port, several separated by commas, and refuses `unix:` where the destinations are TCP.
- **Name tool arguments and outputs by one rule**: Follow the form for each kind of value in [Names of tool arguments and outputs](#names-of-tool-arguments-and-outputs).
- **Keep MCP guidance self-contained**: Write tool descriptions, argument descriptions, `help_get` topics, and error messages concretely enough for agents to determine their next action without external docs.
- **Isolate OS differences internally**: Place OS-specific logic behind `runtime.GOOS` checks or in `_unix.go` and `_windows.go` files.
- **Unrestricted by default, restricted only when specified**: Apply only policies explicitly passed via startup flags. To prevent new tools from bypassing restrictions, implement them as follows.
    - Implement `PathArgs` on input types taking paths. A write through a link is a `PathArgs` write and is checked at the link target.
    - A path whose entry itself the tool changes, that is removes, renames, replaces, or creates as a link, goes in an input type that implements `EntryPathArgs` and is checked with `CheckWriteEntry`.
    - Implement `CommandArgs` on input types spawning programs. The administrative tools (`svc_list`, `svc_status`, `svc_control`, `log_query`, and `proc_kill` with `sudo`) implement `CommandArgs` too, because on Linux they start `systemctl`, `journalctl`, `kill` and `sudo`.
    - Validate network destinations with `d.Policy.CheckHost`, and connect with `d.Policy.DialContext`, so that CIDR rules also apply to the address actually connected to.
- **Check free space before placing large files**: Operations that write large files on the target (transfers, downloads, extraction) check the free space before writing and fail without writing anything when it is short. Tools use `checkSpace`, `bridge` uses `checkRemoteSpace` (`available_bytes` of `fs_stat`), and skill scripts use `df` or `DriveInfo`.
- **Check and quote values that skill scripts pass to the target**: A value that a skill script places in a command for the target's or a jump host's shell is handled in one of two ways.
    - It is limited to characters that no shell treats specially. The target path of `deploy.sh`, `status.sh` and `uninstall.sh` is checked by `safe_path` in `target.sh`. The path is placed without quotes, so `default_paths` in `target.sh` converts a Windows path that contains a space to its 8.3 short name and does not use a candidate without one.
    - It is single-quoted. However, the next hop name and the command that `remote.sh` passes to a jump host's shell are left unquoted when they consist only of letters, digits, `_@%+=:,./-` and spaces, because cmd, PowerShell and POSIX shells all read them as the same words. `plain_word` and `hop_quote` in the shared `posix.sh` do this check and quoting. The replacement with `--args-b64` in `probe.sh` uses the same `plain_word`.
- **Reject values that start with `-`**: Quoted or not, a target path and a route element of `remote.sh` (a host or container name) that a skill script places in a command for the target's or a jump host's shell are rejected when they start with `-`, so that `ssh`, `rm`, `mkdir` and the like never take them as an option.
- **Local temporary files of skill scripts**: Create them with `mktemp`.
- **Commands that skill scripts send to a Windows target**: Write the command as a PowerShell script and send it as one `-EncodedCommand` line built by `ps_encode` in `ps.sh`, so that it does not depend on the default shell of sshd (cmd or PowerShell).
- **Support cancellation of long-running operations**: The handler's `ctx` is cancelled when the client cancels a request; bind all child processes and network operations to `ctx`.
    - Work that belongs to the server's lifetime rather than a request (startup initialization) is bound to its own `ctx`, cancelled by the stop function returned by `server.New`; cancelling a waiting request ends only the wait.
    - Operations that can take long, such as file reads, directory scans, and waits, also follow `ctx`: reads are wrapped in `ctxReader` of `internal/tools/textlines.go`, and scans check `ctx` for each entry (a directory is read in batches, and checked after each batch).
    - A cancelled request does not return a partial result as a success but returns the error of `ctx`. The wait for one OS call that has already started is not interrupted.
- **Keep code comments in English**: Write comments in Go files, shell scripts, Makefiles, workflows, and `SKILL.md` in English (preserve Japanese strings in test data).
- **Maintain Japanese documentation as the single source of truth (SSOT)**: `docs/ja/` is the SSOT and `docs/en/` contains English translations. Update `docs/ja/` first and reflect changes in `docs/en/` in the same change. If they differ, the Japanese version takes precedence. `README.md` and `docs/README.md` include both English and Japanese in that order.
- **Write documents as the final specification**: Documents describe use cases, procedures, verified scope, and limitations. Work history (dates, who confirmed what, investigation steps, log excerpts) goes to `docs/prompts/` instead. See [AGENTS.md](../../AGENTS.md#documentation-policy) for details.
- **Captions**: Place a single line `Table: <description>` on the line before each table, separated by a blank line. Place a single line `Figure: <description>` on the line after each Mermaid code block, separated by a blank line. When a code block needs a caption, place a single line `CodeBlock: <description>` on the line after it, separated by a blank line, and write file paths in it as inline code. A code fence holds only the name of the language (GitHub does not show attributes such as `{.json caption="..."}`).
- **Heading numbers**: Do not number document headings. As an exception, procedure headings in `SKILL.md` are numbered because the body text refers to them by number (such as "step 5.2").

### Names of tool arguments and outputs

Table: Names of tool arguments and outputs

| Kind of value | Form of the name | Examples | Functions to use |
|---|---|---|---|
| A character encoding (such as Shift_JIS) | `charset` or `<target>_charset` | `output_charset`, `stdout_charset` | `readCharset` and `writeCharset` in `internal/tools/args.go` for `charset`; `textenc.ParseAuto` and `textenc.ParseFixed` for `<target>_charset` |
| How the bytes of a value are written as a string (`text`, `base64`, and `auto` for outputs) | `<field>_encoding` | `content_encoding`, `body_encoding`, `response_body_encoding` | `decodeData`, `encodeData` and `dataEncodingArg` in `internal/tools/args.go` |
| A limit on the amount returned | `max_<unit>` | `max_bytes`, `max_lines`, `max_entries`, `max_events` | `boundedArg` and `checkArg` in `internal/tools/args.go` |
| A time for which seconds are fine enough | Ends with `_sec` | `timeout_sec` | `config.Config.TimeoutArg` |
| A time that needs finer steps than a second | Ends with `_ms` | `idle_ms` | `config.Config.TimeoutArg` |

Parse enumerated arguments with `enumArg`, whose error lists the values as `unknown <name> "<value>" (use a, b or c)`.

Detect and decode character encodings with `DecodeWhole` (a whole file) and `Lines` (line by line) of `internal/textenc`.

### Template for verified scope and limitations

Each feature document includes `## Verified scope` and `## Limitations` sections instead of scattering verification notes across the body (do not create a repository-wide summary table).

- **Verified scope**: use a three-column table (`Target | Status | Method and environment`). Put only `Verified` or `Unverified` in the `Status` column; place conditions and details in the other columns or surrounding text.
- **Limitations**: list out-of-scope items and known constraints as bullets.

```markdown
## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Feature or scenario | Verified | Automated test / CI / container / real machine (OS, CPU, libc, product versions) |
| Unverified item | Unverified | None (or scope not yet checked) |

## Limitations

- Out-of-scope item or known constraint.
```

## Adding a tool

1. Define input and output structs with `json` tags for field names and `jsonschema` tags for descriptions. Mark optional arguments with `omitempty` (fields without `omitempty` are required).
2. Implement the handler with signature `func (d *Deps) xxx(ctx context.Context, req *mcp.CallToolRequest, in XxxInput) (*mcp.CallToolResult, XxxOutput, error)`. Returning a non-nil `error` produces a tool result with `isError: true`.
3. Register the tool via `add` in `definitions` (or a group helper such as `registerNet` or `registerAdmin`) with a tool group (`groupFiles`, etc.) and annotations (`readOnly()`, `additive()`, `destructive()`, `network()`). Annotations also govern the default read-only mode (without `--allow-write`) and `--confirm destructive`.
4. If the input struct takes file paths, implement `PathArgs() (read, write []string)` (`internal/tools/policy.go`). Return a path whose entry itself the tool changes (removes, renames, replaces, or creates as a link) from `EntryPathArgs() []string` instead; it is checked with `CheckWriteEntry`.
5. Add integration tests in `internal/server`. Use `testutil.Call` and `testutil.CallErr` to call tools and check results.
6. Update the relevant topic in `internal/tools/help/*.md` and `Instructions` if needed. A limit field name written in a topic (a name that contains `truncated` or ends with `_bytes`) must match a field name of a tool's input or output schema. `TestHelpLimitFieldsAreSchemaFields` in `internal/tools/help_schema_test.go` checks this.
7. Document the tool specification and tool list in the [Tools Reference](tools.md) and the tool group table in the [Reference](reference.md#choosing-tools---tools). The tool list in `tools.md` is the source of the list of tools.
8. These documents also name tools, so check them: `README.md`, the "Tools at a glance" table of `internal/tools/help/overview.md`, the [Operations Guide](operations.md) (the list of tools that need user approval), and the [User Guide](user-guide.md).
9. Run `go test ./cmd/backscratcher`. It checks that the names of the tools registered in code match the tool list of `tools.md` (Japanese and English versions), and that the tool and option names other documents use appear in the reference.

When you add a startup option, add a row to the options table of the [Reference](reference.md#options) (target) or the [Client Subcommand Reference](client.md#syntax) (bridge). The same test checks that the flag names in code match the names in the tables, in both languages. Other documents carry only the lines they need and link to the reference.

```go
add(r, groupFiles, &mcp.Tool{
    Name:        "fs_example",
    Description: "One-line description for agents.",
    Annotations: readOnly(),
}, d.fsExample)
```

Write `Description` and argument descriptions concisely in English for agents, covering purpose, usage scenarios, and related tools.  
Set `Title` to a short label displayed in user approval prompts.  
Format error messages as a single sentence stating both cause and remedy (for example, `old_string occurs 3 times ... Include more surrounding lines to make it unique, or set replace_all`).

## Testing

- **`internal/server`**: Connects a server and client over in-memory transports (`mcp.NewInMemoryTransports`) to exercise each tool. Use `connectWith` to configure policies and client capabilities (elicitation and progress notifications).
- **`internal/testutil`**: Holds test helpers shared across packages (`Call` for tool calls, `ToolNames` and `ToolSet` for tool lists, `FreePort` for unused ports, `WaitFor` for polling, `Main` for test binaries that run `exec_sudo`, and more); do not reimplement them in individual tests.
- **`internal/bridge`, `internal/session`, `internal/cli`**: `internal/bridge` connects an agent, `bridge`, and target `backscratcher` over in-memory transports to verify relaying and file transfers. `internal/session` runs a session on its socket against an in-memory target to verify confirmation, progress routing and cancellation. `internal/cli` restarts the test binary itself as the target (in place of `backscratcher --mcp`) and as a detached session, and runs `call`, `tools` and `session` as commands. Because the macOS temporary directory is too long for socket paths, these tests set `BACKSCRATCHER_SESSION_DIR` to a short directory.
- **OS-dependent and opt-in tests**: Branch test commands on `runtime.GOOS`, and skip (rather than fail) tests when required system services are absent (such as `svc_list` in a container without systemd). The following tests run only when an environment variable is set.
    - `TestSvcControlSystemUnit` runs only with `BACKSCRATCHER_TEST_SYSTEM_UNITS=1` so it does not change the units of a development machine (set by the `Test` step of CI `ubuntu-latest`).
    - `TestSvcControlWindowsServiceTimeout` and `TestSvcControlWindowsServiceEnds` register a Windows service and need administrator rights, so they run only with `BACKSCRATCHER_TEST_WINDOWS_SERVICE=1` (set by the `Test` step of CI `windows-latest`).
- **`internal/ownerdir` (Windows)**: `TestEnsureRefusesADirectoryOfAnotherOwner`, `TestEnsureAcceptsAdministratorsAsOwner` and `TestOpenRefusesAFileOfAnotherOwner` change the owner to another SID, so a non-elevated Windows run skips them; they run in the CI `windows-latest` job, which runs as an administrator.

The tests of environment initialization and `probe.sh` are as follows.

- **Environment initialization tests in `internal/server`**: Call `sessionenv.Serve` from the test binary's `TestMain` and start the writer through real shells.
- **Startup initialization tests (`session_env_startup_test.go`)**: Connect in memory to a server with `--init-command` set and verify waiting, state, and failure and recovery.
- **Tests in `internal/sessionenv` and `internal/proc`**: Verify diff calculation, empty diffs for no-op setup commands, preserving prior state when setup fails, and `argv` execution using a changed `PATH`.
- **The replacement with `--args-b64` in `probe.sh`**: Verified by a `cmd/backscratcher` test that runs `.agents/skills/backscratcher-connect/tests/probe.test.sh` with a test build of `backscratcher` passed in the environment variable `BACKSCRATCHER_BRIDGE` (skipped where `sh` is unavailable).

The Windows tests of `internal/term` (`term_windows_test.go`) check the behavior without a console, and password input on a ConPTY.

- **Without a console**: `IsTerminalHandle` returns false and `FlushInput` does not fail for handles that are not a console (a pipe and a file), and `PromptLine` returns `("", false, nil)` without asking when standard error is not a console.
- **Password input on a ConPTY**: The tests create a ConPTY (`CreatePseudoConsole`) and start the test binary itself as a child process attached to that pseudo console (`TestMain` runs the child side when the environment variable `BACKSCRATCHER_TERM_TEST_HELPER` is set). Where a ConPTY cannot be created, the three tests that use it are skipped with the reason. They check the following.
    - The child's `PromptPassword` returns the typed line.
    - The input does not appear in the pseudo console output (echo off).
    - The console input mode is the same before and after the prompt.
    - Ctrl+C (`\x03`), and Ctrl+Z with Enter (`\x1a\r`), return `ErrInterrupted`.

On Linux, Windows-specific code can be checked statically via `make vet` (`GOOS=windows go vet`). After modifying files such as `proc_windows.go`, run `go test ./...` on Windows or in CI.  
For manual verification over standard I/O, see [Verifying the setup in the User Guide](user-guide.md#verifying-the-setup).

### Measuring the share of a port forward on a slow link

Two measurements show how much of a narrow link a port forward gets while a file transfer runs in the same direction. Both print one line that starts with `share:`, and neither runs in CI.

#### In-process measurement

```sh
BACKSCRATCHER_TEST_BANDWIDTH=1 go test ./internal/channel -run TestShareOnSlowLink -v -count=1
```

Over a rate-limited link (`rateWriter`), this runs one port-forward stream (`KindForward`) that writes continuously in one direction against one of two loads: four parallel `KindTransfer` streams (the kind `transfer_push` uses), or 1 MiB MCP messages (four in parallel, like large tool output). Measurement begins after a 2-second warm-up.

- `BACKSCRATCHER_TEST_BANDWIDTH_RATE`: Link rate (bytes per second; default `1 MiB/s`)
- `BACKSCRATCHER_TEST_BANDWIDTH_SECONDS`: Measured duration in seconds (default `20`)
- `BACKSCRATCHER_TEST_BANDWIDTH_BUFFER`: Buffer size in bytes placed between the writer and the link (emulating ssh pipe and socket buffers)
- `BACKSCRATCHER_TEST_BANDWIDTH_LIMIT`: In-flight limit in bytes on both ends

In the output, `link` is the bytes `bridge` wrote to the link during the measurement window. `fwdbytes` and `transferbytes` or `mcpbytes` are the payload bytes of the frames written at the same point in the same window, counted separately for port forwarding, file transfer, and MCP. `forward` and `transfer` or `mcp` are their shares of `link`, and the shares add up to the efficiency (`efficiency`). The rest is frame headers and control frames, so the efficiency never exceeds 100%. The figures are in [Slow-link measurement results](#slow-link-measurement-results).

#### Measurement over a real SSH route

```sh
scripts/measure-forward-share.sh dist/backscratcher [RATE]
```

Pass the binary built by `make build`. `RATE` is an integer in bytes per second with an optional `K`, `M`, `KiB`, or `MiB` suffix (default `1MiB`); `0` is an unlimited link, which measures fast-link throughput from the transfer time (`seconds`).

The script connects with `session start --detach` to sshd in an Oracle Linux 10 container (a free port on `127.0.0.1`) through a `ProxyCommand` relay (`python3`) that limits both directions to the rate. It runs a 64 MiB `transfer_push` (`parallel` 4) and a local forward writing continuously to a receiver in the container, then prints the bytes passed from this machine to the container (`link`), the bytes received (`fwdbytes`), and their ratio as `forward`.

`link` includes overhead such as SSH encryption, and `fwdbytes` is the amount of data the receiver got, before compression. This differs from the [in-process measurement](#in-process-measurement), which counts the frames written to the link, so the shares are not directly comparable. Compression is on by default and takes `forward` far above 100%, so set `BACKSCRATCHER_TEST_COMPRESS=off` to read the share.

- `BACKSCRATCHER_TEST_RUNTIME`: Container runtime command (`podman` (default) or `docker`)
- `BACKSCRATCHER_TEST_IMAGE`: Base image (default `docker.io/library/oraclelinux:10`)
- `BACKSCRATCHER_TEST_SIZE_MIB`: File size in MiB (default `64`)

The SSH configuration and key are created in a temporary directory (`ssh -F`); the user's `~/.ssh` is not used. On exit the script removes the session, the container, and the temporary directory. It needs `podman` or `docker`, `ssh`, `ssh-keygen`, and `python3`, and uses the network to pull the image.

### Measuring channel compression

```sh
BACKSCRATCHER_TEST_COMPRESSION=1 go test ./internal/channel -run 'TestCompressionOnLinks|TestCompressionThreshold' -v -count=1
```

- `TestCompressionOnLinks`: Sends MCP JSON text and text and random data on a `KindTransfer` stream with `off` and each level, over a link limited to 1 MiB/s (`BACKSCRATCHER_TEST_COMPRESSION_RATE`; data size `BACKSCRATCHER_TEST_COMPRESSION_MIB`, default `4`) and over an unlimited link (`BACKSCRATCHER_TEST_COMPRESSION_FAST_MIB`, default `32`), printing wire bytes and time on lines starting with `compression:`.
- `TestCompressionThreshold`: Prints how much one frame shrinks, and how long it takes, by size on lines starting with `threshold:`.
- `scripts/measure-forward-share.sh`: Accepts `BACKSCRATCHER_TEST_COMPRESS` (`off`, `fastest`, `default`, or `better`; passed to `session start` as `--compress`, printing `compression` totals from `session status`) and `BACKSCRATCHER_TEST_FORWARD_DATA` (`zero` (default) or `text`; the data sent over the port forward).

The results are in [the measurements of channel compression](client.md#measurements).

## CI

GitHub Actions (`.github/workflows/ci.yml`) runs the following jobs on every push to `main`, every pull request, and manual runs (`workflow_dispatch`).

Table: CI jobs

| Job | Description |
|---|---|
| `test (ubuntu-latest)` | Checks that skill scripts are executable and checks text encoding, then `go vet` (Linux, Windows, macOS), `go test`, a data race check (`go test -race`), coverage (`make cover`; the table goes to the job summary, `$GITHUB_STEP_SUMMARY`), `govulncheck` (`make check-vulncheck`) |
| `test (ubuntu-24.04-arm)` | `go vet` and `go test` on arm64 Linux |
| `test (windows-latest)` | `go vet` and `go test` on Windows Server 2025 (including ConPTY, services, Event Log, registry, and password input on the console in `internal/term`) |
| `test (macos-latest)` | `go vet` and `go test` (`macos-26-arm64`, arm64; verifying local `bridge` operation) |
| `test (macos-26-intel)` | `go vet` and `go test` (amd64 macOS; verifying local `bridge` operation) |
| `sudo` (`ubuntu-latest`, `ubuntu-24.04`) | Tests with `sudo` that needs a password (authentication, ending at a timeout and a cancellation, `left_running`, `sudo` started from a `pty` job, and the command at the end of the connection). Runs twice, with `use_pty` disabled and enabled. `ubuntu-latest` is sudo-rs and `ubuntu-24.04` is traditional sudo |
| `skills` (`ubuntu-latest`, `ubuntu-24.04-arm`) | Static checks of the skills and the Go code, the skill Node.js tests, and the skill tests that use containers ([Checks of the skills job](#checks-of-the-skills-job)) |
| `skills-windows` | Check of the skill `.ps1` files with a pinned PSScriptAnalyzer, the version range table test (`Test-EngineRange` in `download.ps1`; Windows PowerShell 5.1 and PowerShell 7), the test of the configuration file and its ACL (`config-acl.test.ps1`), and the test of the `NO_PROXY` setting (`no-proxy.test.ps1`) |
| `ssh-windows` | Tests of deployment and a session over SSH to a Windows OpenSSH server ([Steps of the ssh-windows job](#steps-of-the-ssh-windows-job)) |
| `dns-lib (amd64)`, `dns-lib (arm64)` | Runs `make dns-lib` in an AlmaLinux 8 (glibc 2.28) container and tests the result both there and on the runner's newer glibc (`.github/workflows/dns-lib.yml`) |
| `build` | After `test`, `sudo`, `skills`, `skills-windows`, `ssh-windows`, and `dns-lib` succeed, places the `dns-lib` outputs in `dist/`, runs `make release`, and retains `dist/release/` as an artifact for 14 days |

Additional notes on the jobs:

- **Ubuntu checks and `Makefile`**: The checks shared with `make check` are defined in the `Makefile`, and CI calls targets such as `make check-modes`. The exceptions are `go vet` for the runner's own OS and `go test`, which CI runs directly without a target. `make check` runs the shared checks on a development machine ([Checks run by make check](#checks-run-by-make-check)). `govulncheck` runs at the version from the `tool` directive in `go.mod` ([Pinned versions](#pinned-versions)).
- **`sudo` job verification**: Password-authenticated `sudo` tests run on `ubuntu-latest` (sudo-rs) and `ubuntu-24.04` (traditional sudo).
    - The sudoers file for `bstest` (`timestamp_timeout=0`) gets `Defaults:bstest !use_pty` on the first run and `Defaults:bstest use_pty` (replacing that line) on the second run.
    - Before each run's tests, the job verifies both settings by behavior and prints one line (`timestamp_timeout=0: applied`, `use_pty=off`, etc.): `timestamp_timeout=0` is confirmed when `sudo -n true` fails right after `sudo -A true`, and `use_pty` is checked inside a pseudo-terminal created by `script` by comparing `tty` outside `sudo` with `tty` inside a `sudo`-launched command (same = disabled, different = enabled). Any unexpected result fails the job.
    - If sudo-rs (`ubuntu-latest`) rejects `!use_pty` or does not disable PTY allocation with it, the first run is skipped with the reason printed.
    - `TestSudoConnectionEnd` prints a `connection-end:` line and `TestSudoLeftoverAtConnectionEnd` prints a `leftover-at-connection-end:` line, and the job fails if either test is skipped.
- **Platform runners**: `ubuntu-24.04-arm` runs only `go vet`, `go test`, and the shell completion check on arm64 Linux. `macos-latest` (`macos-26-arm64`, arm64) and `macos-26-intel` (amd64 macOS) each run only `go vet`, `go test`, and the shell completion check for local `bridge` operation. See [Testing](#testing) for the tests that run only when an environment variable is set and the runners that set it.
- **Shell completion checks**: `scripts/check-completion.sh` loads the completion scripts into real shells and checks the candidates.
    - The two Linux runners run `sudo apt-get install -y zsh fish` first and check bash, zsh, and fish.
    - The two macOS runners check default bash (3.2) and zsh.
    - On `windows-latest`, Git Bash (`shell: bash`, `backscratcher.exe`) is checked, and PowerShell 7 and Windows PowerShell 5.1 are checked with `scripts/check-completion.ps1`.
    - `BACKSCRATCHER_COMPLETION_REQUIRE` (comma-separated; `bash,zsh,fish` on Linux, `bash,zsh` on macOS, `bash` on Windows) lists required shells and fails instead of printing `skip` when one is missing (unset in local runs, missing zsh or fish prints `skip`).

Register every `.sh` under `.agents/skills` as executable (Git mode 100755), whether it is run directly or with `sh`. Add new scripts with `git update-index --chmod=+x`. CI fails when a `.sh` is not 100755.

Fix `shellcheck` findings (default severity; `-x` also checks sourced libraries), PSScriptAnalyzer findings (default rules), and ruff findings (default rules; user configuration files are not read) with an equivalent form that keeps the script's behavior. Only when no such form exists, add a disable directive (`# shellcheck disable=SCxxxx`, `SuppressMessageAttribute` with a `Justification` for PSScriptAnalyzer, or `# noqa: XXXnnn` for ruff) to that line or function, with a comment that gives the reason. Do not exclude rules for the whole repository in a settings file. Point to sourced libraries with `# shellcheck source=`.

`.gitattributes` normalizes the line endings of text files to LF (CRLF for `.cmd` and `.bat`). The CI text encoding check fails when a text file tracked by Git contains CR (except `.cmd` and `.bat`) or starts with a UTF-8 BOM, or when a skill script (`.sh`, `.ps1`, `.mjs`, `.py`, or `.env` under `.agents/skills`) contains non-ASCII characters.

Test output filters `go test -v` to show only result lines and indented `file.go:line:` lines, which contain failure and skip reasons as well as test log messages (including lines from non-test files such as `testing.go` for cleanup errors).

### Checks of the skills job

The static checks and the tests without containers run on `ubuntu-latest` only. The container tests use images of each runner's architecture and print the architecture in the log.

Table: Checks of the skills job

| Check | Description | Runner |
|---|---|---|
| Format of the Go code | `gofmt -l` check | `ubuntu-latest` only |
| Node.js tests | The skill Node.js tests (`node --test`) | `ubuntu-latest` only |
| Static check of shell scripts | `shellcheck` | `ubuntu-latest` only |
| Python script checks | `make check-python`, with a pinned ruff installed in a virtual environment | `ubuntu-latest` only |
| Version range table test | `satisfies` in `resolve_extensions.py` | `ubuntu-latest` only |
| Skill shell tests | Tests of the VS Code Remote - SSH, code-server, and connect skills in Oracle Linux 8, 9, and 10 containers | Both |
| Connection through Docker Engine | `docker cp`, and `exec_run` and `fs_read` through `docker exec -i` (`docker-engine.test.sh`) | Both |
| Alpine (musl) target | remote-dns (`remote-dns-musl.test.sh`) | Both |
| Connection through kubectl | `kubectl cp` to a Pod of a kind cluster, and `sys_get_info`, `exec_run`, and `fs_read` through `kubectl exec -i` (`kubectl.test.sh`) | `ubuntu-latest` only |
| Deployment and option values over SSH | Checks in Oracle Linux 10 and Debian 13 containers running sshd (`ssh-e2e.test.sh`): direct routes to bash, zsh and dash, and nested routes with one relay (bash to zsh, dash to dash) and with two relays (bash to zsh to zsh, dash to dash to dash) | Both |
| Session over SSH | Checks over direct SSH to bash on Oracle Linux 10 (`ssh-e2e.test.sh`), including reconnecting with `--reconnect` | Both |

### Steps of the ssh-windows job

The `ssh-windows` job uses the OpenSSH server of the `windows-latest` runner itself as the target and runs the following steps in order.

1. Enables and starts the OpenSSH server and prints its version. It installs the server with `Add-WindowsCapability` when missing.
2. Registers the test key. For an administrator user, it uses `administrators_authorized_keys` and sets its ACL.
3. Checks deployment and a session over SSH from Git for Windows bash to `127.0.0.1` for each default shell of sshd (unset (cmd), Windows PowerShell 5.1, PowerShell 7, Git for Windows bash). It also checks `probe.sh` over a nested route through the same sshd twice with that shell as the jump host (`ssh-windows.test.sh`).
4. Creates a local user whose name contains a space and checks deployment over SSH as that user (`ssh-windows-space.test.sh`). It skips with a warning when the user or a short name cannot be prepared. It also checks that `net_list_listeners` and `net_list_connections` return process names over the connection of this user, who is not an administrator.

### Link check of the documents

`go test` checks the links of the documents with the tests in `internal/doclinks`. It runs on every runner of the CI `test` job (`ubuntu-latest`, `ubuntu-24.04-arm`, `windows-latest`, `macos-latest`, and `macos-26-intel`).

- Files: `README.md`, `AGENTS.md`, every `.md` under `docs/` (including `docs/prompts/`), and each skill's `SKILL.md`. They are collected from the file system, so `.md` files that Git does not track are checked too.
- Checked: the target file or directory of each relative link (with the exact case), and the heading anchor of links with `#` to a `.md` file or within the same document. External URLs (anything starting with a scheme such as `https:`) are not checked.
- Documents (`docs/ja/`, `docs/en/`, `README.md`, `docs/README.md`, and `.agents/skills/*/SKILL.md`) fail when a relative link points at `docs/prompts/`. This includes a link to the directory itself, and the check fails whether or not the target exists. Only the documents listed here are subject to this rule.
- Skipped: fenced code blocks, code spans, HTML comments, and the front matter of `SKILL.md`. Reference-style link definitions, HTML `<a href=...>`, and links or tags in headings fail, so that no link escapes the check.
- Anchor rule: as on GitHub, letters are lowercased; everything other than letters, digits, `-`, `_` and spaces (ASCII punctuation, Japanese punctuation and brackets, full-width spaces, and so on) is removed; each space becomes `-`. A repeated anchor gets `-1`, `-2`, and so on. Example: `ツールの選択 (--tools)` becomes `ツールの選択---tools`.

A failure is reported as `path:line: [text](target): reason`. Fix the link to point to the right target. Replace a link from one of those documents to `docs/prompts/` with the path in inline code, or with a link that points elsewhere. Records in `docs/prompts/past/` are fixed under the exception in `AGENTS.md`. Moving records from `docs/prompts/current/` to `docs/prompts/past/` breaks links from other records, so the PR that moves them updates those links.

The same tests check the code fences of those documents. A fence may be followed only by one language name, or by nothing. A language name starts with a letter or digit and contains only letters, digits, `+`, `#`, `_`, `.`, and `-`. Fences in block quotes are not checked.

A failure is reported as `path:line: code fence with more than a language name: <text>`. Keep only the language name on the fence, and move the caption to a `CodeBlock:` line after the code block.

## Releases

Publishing a GitHub Release, or moving an existing tag onto another commit, triggers `.github/workflows/release.yml`. The workflow builds binaries stamped with the release tag (for example `v20261202.0.0`) and attaches the following files to the Release. Editing the release notes does not rebuild, so published archives are not replaced. When a tag is moved, files with the same name are replaced and archives left under an older name are removed.

Table: Files attached to a Release

| File | Contents |
|---|---|
| `backscratcher-mcp-<version>-bin.zip`, `backscratcher-mcp-<version>-bin.tar.gz` | Standard GitHub source archive layout bundled with prebuilt binaries |
| `SHA256SUMS` | SHA-256 of the two archives above (`sha256sum -c` format) |

`<version>` is the tag name, including the leading `v` (tag `v20261202.0.0` produces `backscratcher-mcp-v20261202.0.0-bin.zip`). Tags take the form `vYYYYMMDD.N.N`.  
Under `backscratcher-mcp-<version>/`, each archive contains the `git archive` tree plus:

Table: Files added to release archives

| Path | Contents |
|---|---|
| `dist/` | Six executables produced by `make dist` and the remote DNS adapters `libbackscratcher_dns-linux-{amd64,arm64}.so` |
| `.agents/skills/backscratcher-connect/bin/` | The same executables, adapters, and `VERSION` (making the skill usable immediately after extraction) |

The release workflow builds and tests the adapters on a runner of each architecture with the same `dns-lib.yml` used by CI.

The workflow has three jobs. The `dns-lib` job builds the adapters. The `build` job tests and builds with only `contents: read` and writes `SHA256SUMS`. The `upload` job has `contents: write`, `id-token: write`, and `attestations: write`; it receives the output of the `build` job, creates a build provenance attestation for the archives with `actions/attest-build-provenance`, and attaches the files to the Release. The `upload` job neither checks out nor runs repository code. Actions in the workflows are pinned to commit SHAs, with the version in a trailing comment.

### Verifying downloaded archives

In the directory where you downloaded the Release assets, run:

```sh
sha256sum -c SHA256SUMS --ignore-missing
gh attestation verify backscratcher-mcp-<version>-bin.tar.gz --repo Hondarer/backscratcher-mcp
```

`sha256sum -c` checks that the archive matches `SHA256SUMS`. `gh attestation verify` checks that the archive was built by this repository's release workflow (the GitHub CLI is required; the `.zip` can be verified the same way).

To build identical archives locally, run `make release VERSION=v20261202.0.0` (written to `dist/release/`). Both adapters must be in `dist/` first: build the host architecture with `make dns-lib` and take the other from a CI artifact (`dns-lib-<arch>`).

Document per-version changes in the GitHub Release notes. When a release includes breaking changes—such as changes to startup options, environment variables, output formats, or procedures—list them at the top of the release notes so users see them first.

## Dependencies

The Go version used to build is the `toolchain` line in `go.mod`. `actions/setup-go` in CI (`ci.yml`, `dns-lib.yml`) and in the release workflow (`release.yml`) uses `go-version-file: go.mod`: the `toolchain` line when it is present, otherwise the `go` line. The `go` line is the minimum language version this module requires. The `toolchain` line tracks the latest Go 1.27 patch. When a new patch is released, update only that line.

`.github/dependabot.yml` checks Go modules (`gomod`) and GitHub Actions (`github-actions`) every week and opens pull requests. Those pull requests are not merged automatically. Review the diff, and for a module update run `go mod tidy` and then `make` before merging. When the diff includes the `go` line or the `toolchain` line, merge only after CI passes on that version. A pull request that changes the `toolchain` line is how a Go patch release is adopted.

`make check-vulncheck` (`go tool govulncheck ./...`) fails when a function the program actually calls has a known vulnerability. Fix a failure as follows.

- For a vulnerability in a module, update that module to the fixed version or newer (`go get`, `go mod tidy`, `make`).
- For a vulnerability in the standard library or the toolchain, raise the `toolchain` line to a patch that contains the fix.
- When no fix has been released yet, do not disable the check. Update after a fix is released. Until then, CI fails.

Table: Direct dependencies

| Module | Purpose |
|---|---|
| `github.com/modelcontextprotocol/go-sdk` | Official MCP Go SDK (stdio transport, JSON-RPC, schema generation and validation) |
| `golang.org/x/text` | Character encoding conversion (pure Go, preserving static linking) |
| `golang.org/x/net` | DNS message parsing and packing (`dns/dnsmessage`, for the remote-dns loopback DNS server) |
| `golang.org/x/sys` | Windows API calls (ConPTY, Service Control Manager, registry, disk usage) |
| `github.com/creack/pty` | Pseudo-terminal allocation on Linux and macOS |
| `charm.land/cvt` | Virtual terminal emulator (for `job_read` `screen` mode; pure Go, Apache License 2.0) |
| `github.com/itchyny/gojq` | jq expression evaluation of `data_query` (pure Go, MIT) |
| `go.yaml.in/yaml/v3` | YAML reading of `data_query` (pure Go, MIT and Apache-2.0) |
| `modernc.org/sqlite` | SQLite reading of `sqlite_query` (pure Go, so `CGO_ENABLED=0` still works; BSD-3-Clause) |
| `github.com/google/jsonschema-go` | Generation of the tools' input schemas, and argument checks in `call` (MIT) |
| `github.com/klauspost/compress` | Zstandard compression and decompression (channel compression, reading compressed files; pure Go, BSD-3-Clause and others) |
| `github.com/ulikunitz/xz` | xz decompression (reading compressed files; pure Go, BSD-3-Clause) |

After updating dependencies, run `go mod tidy` and verify with `make`.

### Pinned versions

The check tools that CI and `make check` use are pinned.

Table: Pinned versions

| Tool | Where the version is written | How to update |
|---|---|---|
| govulncheck | `tool golang.org/x/vuln/cmd/govulncheck` and the `require` of `golang.org/x/vuln` in `go.mod` | Included in Dependabot's `gomod` updates. To raise it by hand, run `go get -tool golang.org/x/vuln/cmd/govulncheck@vX.Y.Z`, `go mod tidy`, and `make check` |
| ruff | The `Python checks` step of the `skills` job in `.github/workflows/ci.yml` (`pip install ruff==X.Y.Z`) | Change the version by hand, pass `make check-python` locally with the same `ruff` version, then pass CI |
| PSScriptAnalyzer | The `PSScriptAnalyzer` step of the `skills-windows` job in `.github/workflows/ci.yml` (`Install-Module -RequiredVersion X.Y.Z`) | Change the version by hand, then pass CI |

Only `go tool` and `go mod` use the `tool` directive of `go.mod`. It is not among the dependency packages of `cmd/backscratcher` (`go list -deps ./cmd/backscratcher`), so it is not in the released binary. `golang.org/x/vuln` and those of its dependencies that are not in the binary (`golang.org/x/tools`, `golang.org/x/mod`, `golang.org/x/telemetry`) are licensed under BSD-3-Clause. As `go.mod` keeps a single version of each module, an update of `golang.org/x/vuln` can raise the versions of `golang.org/x/net`, `golang.org/x/sys`, and `golang.org/x/text`, which are in the binary.

## Supported operating systems

OS support follows the [minimum requirements](https://go.dev/wiki/MinimumRequirements) of the Go toolchain used to build releases (the `toolchain` directive in `go.mod`).

Table: Supported operating systems

| OS | Requirement | CPU |
|---|---|---|
| Windows | Windows 10 / Windows Server 2016 or later (`pty` jobs require Windows 10 1809 / Windows Server 2019 or later) | `amd64` / `arm64` |
| Linux | Kernel 3.2 or later | `amd64` / `arm64` |
| macOS | macOS 13 or later (used locally as `bridge`) | `amd64` / `arm64` |

Older OS versions and WSL 1 are unsupported. Use WSL 2 to run the Linux binary on Windows.

On Windows, antivirus software may falsely flag unsigned Go binaries; consider code signing when distributing executables.

## Multiplexed channel, proxy, port forwarding, and remote DNS architecture

For user-facing specifications, see [HTTP proxy through the client](client-proxy.md), [Port forwarding over SSH stdio](port-forward.md), and [Client-side name resolution (remote-dns)](remote-dns.md).

Arrows show the main dependency directions. The bridge and target tools do not depend on each other; both use shared components built on the channel.

```mermaid
flowchart TB
    Bridge["internal/bridge"] --> Proxy["internal/clientproxy"]
    Bridge --> Forward["internal/forward"]
    Bridge --> DNS["internal/remotedns"]
    Server["internal/server"] --> Tools["internal/tools"]
    Server --> Proxy
    Server --> Forward
    Server --> DNS
    Tools --> Proxy
    Tools --> Forward
    Tools --> DNS
    Tools --> Jobs["internal/jobs"]
    Tools --> Proc["internal/proc"]
    Jobs --> Proc
    Proxy --> Channel["internal/channel"]
    Forward --> Channel
    DNS --> Channel
```

Figure: Dependencies of the multiplexed channel and related packages

### Package responsibilities

- **`internal/channel/`**: Multiplexes protocol v3 directly over the raw byte stream (`channel.StreamTransport`, `*mcp.IOTransport`, or `*mcp.StdioTransport`) between `bridge` and the target, exposing MCP messages upward as an `mcp.Connection`. Compression and shared channel helpers also live here.
- **`internal/clientproxy/`**: Implements the target relay proxy, connections from the bridge, and diagnostics and rule updates (`proxy_status`, `proxy_rules_update`) on top of `internal/channel/`.
- **`internal/forward/`**: Implements local forwards, remote forwards, SOCKS5, and the forwarding management tools (`forward_*`) on top of `internal/channel/`.
- **`internal/routeproxy/`**: Implements `backscratcher connect`. It sends `CONNECT` to the SSH route proxy (including Basic authentication from the first request when a user name is given) and relays bytes unchanged between standard input/output and the proxy. The password file is checked with `ownerdir.OpenPrivate` (requiring a regular file accessible only to the current user, `Administrators`, `SYSTEM`, and `CREATOR OWNER` on Windows), and password prompts use `internal/term/`. It does not use `internal/channel/`.
- **`internal/sshpass/`**: Implements storing SSH passwords and answering the prompts of `ssh`.
    - `backscratcher ssh-pass`: Manages the store (DPAPI and a user-only DACL on Windows).
    - `backscratcher ssh` and `backscratcher scp`, including wrappers under the names `ssh` and `scp`: Check the version with `ssh -V`, set `SSH_ASKPASS`, and run the other `ssh` or `scp` in `PATH` (exec on Linux and macOS, a child in a Job Object on Windows).
    - `Serve`: Answers when `ssh` invokes it. `main` checks it before the `ssh` and `scp` names because `SSH_ASKPASS` may point to a link named `ssh`. It answers only `ssh`-formatted prompts (`USER@HOST's password:`, and `(USER@HOST) Password:` from 8.5 on). A second prompt from the same `ssh` process means that the stored password was rejected. The process is identified by PID and start time (using the outermost consecutive `ssh.exe` ancestor on Windows to account for Git for Windows fork emulation).
    - `Env`: `bridge` uses it to build the environment before starting `ssh`.
- **`internal/remotedns/`**: Implements the target-side UNIX domain socket listener, remote DNS adapter (`preload.c`) placement, the loopback DNS server (`stub.go`, used with `--remote-dns-listen`), changing and restoring the resolver configuration of Windows and Linux (`osconfig_windows.go`, `osconfig_linux.go`, `--remote-dns-configure`), and `bridge`-side name resolution on top of `internal/channel/`.

### Protocol v3 (internal/channel/)

#### Framing and handshake

Both directions start with an 8-byte preamble (`\x00BSCH\x03\x00\x00`), followed by frames with a fixed 16-byte big-endian header (`Type`, `Flags`, `Reserved`, `StreamID`, `Length`) and payload. High-frequency frames carry raw binary without Base64; low-frequency control frames carry JSON payloads:

- **High-frequency (raw binary)**: `DATA` (up to 32 KiB), `MCP`, `MCP_PART` (splitting MCP messages above 64 KiB into 32 KiB chunks), 4-byte `WINDOW`, 8-byte `ACK`, and 8-byte `PING`/`PONG` nonces.
- **Low-frequency control (JSON)**: `HELLO`, `OPEN`, `OPEN_RESULT`, `CLOSE`, `LISTEN`, `LISTEN_RESULT`, `UNLISTEN`, and `REPORT`.
- **No payload**: `READY` and `HALF_CLOSE` (the end of sending in one direction of a stream).

The target peeks the first incoming byte: `0x00` enters the v3 binary handshake, while any other byte is replayed into plain JSON-RPC to inspect the first message. Legacy v2/v1 notifications (`backscratcher/channel/*` and `backscratcher/proxy/*`) fail with an error that asks to update both ends. Standard MCP traffic passes through unchanged unless the target has `--permit-proxy` or `--remote-dns` (the options that permit port forwarding alone do not prevent it).

Startup exchanges features (`file_transfer`, `http_proxy`, `forward_local`, `forward_remote`, `remote_dns`) via `HELLO`, registers persistent remote forwards via `LISTEN`, and proceeds to MCP initialization after `READY`.

#### Streams and concurrency limits

Either side can open streams (`bridge` uses odd IDs, the target uses even IDs). Both ends enforce:

- Total streams: `MaxStreams = 64`
- Reserved exclusively for `KindDNS`: `ReservedDNSStreams = 8` (`MaxNonDNSStreams = 56` for non-DNS kinds combined; `KindDNS` may also use idle shared slots up to 64)
- `KindTransfer` limit: `MaxTransferStreams = 16`

Streams opened from the target side are restricted to negotiated features: port forwarding (`forward`) accepts only incoming connections for remote forwards registered by `bridge` via `listen`, proxy streams (`http`, `connect`) accept only destinations allowed by `bridge`'s [destination rules](client-proxy.md#destination-allow-and-deny-rules) (`--proxy-allow-host`, `--proxy-deny-host`, and others), and name resolution streams (`dns`) perform only name resolution via `bridge`'s resolver.

#### Scheduling, flow control, and keepalive

A single writer flushes each frame via `bufio.Writer` in priority order:

1. `ACK`, `PING`, and `PONG` (bypassing and excluded from `inFlightLimit`)
2. Control frames (`CLOSE`, `OPEN_RESULT`, `LISTEN_RESULT`, `UNLISTEN`, `REPORT`)
3. The MCP class and the data class (`WINDOW`, then `DATA`)

When both MCP and data are queued, the writer favors whichever side has sent fewer bytes, accounted via `channel.Meter` or exact wire length (`16 + len(payload)`). A class with nothing to send keeps at most 1 MiB of credit (`fairLag`). Even when only MCP is queued, if the writer has just sent data and data has sent fewer bytes, it waits up to 1 ms (`dataGrace`) for the next data frame.

In-flight control also accounts exact wire bytes up to `inFlightLimit` (1 MiB), and each stream has a 512 KiB receive window.

In addition to the 30-second write-stall watch, `bridge` runs channel-layer `PING`/`PONG` keepalive by default (`--keepalive` default 30s, `--keepalive-timeout` default 30s; the target always echoes `PONG` immediately).

#### Slow-link measurement results

Results of the [in-process measurement](#in-process-measurement) (`TestShareOnSlowLink`). Environment: Oracle Linux 8.10 on WSL2 (Linux 6.18, amd64), Intel Xeon Gold 6254, Go 1.27.5. The measurement was run 3 times at 1 MiB/s for 20 seconds; values that varied are shown as ranges.

Table: Slow-link measurement results (1 MiB/s, 20 seconds, 3 runs)

| Load | `forward` share | Load share | Efficiency | `link` (bytes) | `forward` (bytes) | Load (bytes) |
| --- | --- | --- | --- | --- | --- | --- |
| File transfer (4 parallel `KindTransfer` streams) | 19.9% | 80.0 to 80.1% | 100.0% | 20,227,728 to 20,260,512 | 4,030,464 | 16,187,392 to 16,220,160 |
| MCP (4 parallel writers of 1 MiB messages) | 49.9 to 50.0% | 50.0 to 50.1% | 100.0% | 20,228,378 to 20,261,162 | 10,092,544 to 10,125,312 | 10,125,802 |

Shares are payload as a percentage of `link`; the `forward` share and the load share add up to the efficiency.

### Channel compression and byte accounting

For the user-facing specification, see [Channel compression](client.md#channel-compression---compress). Implementation lives in `internal/channel/compress.go`.

- **Negotiation (`compression` field in `HELLO`)**: `bridge` sends `{"methods": ["zstd"], "level": "default"}` (omitted with `--compress off`); the target answers `{"method": "zstd"}` or `{"refused": "--no-compress" | "no common method"}` (omitted when `bridge` did not ask). It is a field rather than a feature name because older receivers reject unknown feature names while ignoring unknown fields. Without `compression`, neither side compresses (wire bytes stay unchanged). The target treats an unknown level as `default`.
- **Framing and zstd mode**: Header bit `flagCompressed` (`0x02`) in `Flags` appears only on `MCP`, `MCP_PART` (combinable with `flagMore`), and `DATA`; appearing on an unnegotiated connection or any other frame type is a protocol violation and closes the connection. Each payload is an independent zstd frame processed through one per-connection encoder/decoder using `EncodeAll` and `DecodeAll`. Frames share no context so that size-based inference is limited to one frame and the sender can compress before queuing, which lets fair-share scheduling see wire bytes.
- **Threshold, splitting, and limits**: Payloads under 256 bytes or that do not shrink are sent uncompressed. Splitting `MCP` messages above 64 KiB into 32 KiB `MCP_PART` frames happens before compression. Decompression checks the content size in the zstd header first and rejects frames exceeding type limits (32 KiB for `DATA` and `MCP_PART`, 64 MiB for `MCP`) without decompressing; decoder memory and window are also capped at 64 MiB.
- **Byte accounting**: `inFlightLimit`, `ACK`, fair-share scheduling (`Meter`), and the write-stall watch count wire bytes after compression because they bound link and intermediate buffer occupancy. Each stream's 512 KiB flow-control window and `WINDOW` count decompressed bytes because they bound actual receiver buffer memory.

### Shared channel helpers

`internal/channel/` also provides parts shared by higher-level features. `Incoming.Answer` answers an incoming stream (dial, reject on failure, accept), `Relay` relays both directions (passing half-closes on, idle timeout, linger), and `Describe` maps failure codes to results (`allowed`, `denied`, `failed`) and fixed reason strings. Status tool outputs embed `EventHead`, `Outcome` and `Recent`, and `Snapshot` builds them from the history and session state. Reasons are fixed strings; network error text, which can contain credentials, is never recorded.

## Starting and ending processes

### Shells

The `command` argument is passed to the shell selected by `shell` as follows:

Table: How shells are started

| shell | OS | Invocation |
|---|---|---|
| `sh` | Linux (default) | `sh -c '<command>'` |
| `bash` | Linux | `bash -c '<command>'` |
| `cmd` | Windows | `"%ComSpec%" /d /s /c "<command>"` |
| `powershell` | Windows (default) | `powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -OutputFormat Text -Command "$input \| . ([ScriptBlock]::Create(...<base64>...))"` |
| `pwsh` | Windows, Linux | `pwsh -NoProfile -NonInteractive -ExecutionPolicy Bypass -OutputFormat Text -Command "$input \| . ([ScriptBlock]::Create(...<base64>...))"` |

PowerShell is the default shell on Windows because passing the command line as UTF-16LE base64 avoids quote interpretation by `cmd` and SSH and normalizes output to UTF-8.  
`-Command` receives a short loader that decodes and executes the base64 script, piping standard input via `$input` in the current scope. `-EncodedCommand` is avoided because Windows PowerShell 5.1 writes errors, warnings, and progress streams to standard error as CLIXML (XML) when started with `-EncodedCommand`.

The following statements are prepended to the PowerShell script:

Table: Statements prepended to a PowerShell script

| Statement | Purpose |
|---|---|
| `$ProgressPreference = 'SilentlyContinue'` | Suppress progress output (initial module loading, `Invoke-WebRequest`, etc.) |
| `if ($PSStyle) { $PSStyle.OutputRendering = 'PlainText' }` | Suppress PowerShell 7 ANSI color sequences (no-op on 5.1) |
| `[Console]::OutputEncoding = [System.Text.Encoding]::UTF8` | Normalize PowerShell output to UTF-8 |

Errors are written to standard error and `Write-Warning` messages to standard output as plain text (standard `-Command` behavior).  
Exit code handling is appended to the script so exit codes follow the same rules as `sh -c` on Linux:

Table: PowerShell exit codes

| Result of the last statement | Exit code |
|---|---|
| Succeeded (`$?` is true) | `0` |
| Failed, and a native command set a non-zero `$LASTEXITCODE` | `$LASTEXITCODE` |
| Failed, and `$LASTEXITCODE` is 0 or unset (cmdlet failure) | `1` |
| Exited via `exit N` | `N` |
| Terminated by an unhandled exception (`throw`, etc.) | `1` |

If a native command invoked from PowerShell outputs Shift_JIS and appears garbled, specify `"shell": "cmd"` (`cmd` is started with `/d` to disable AutoRun and receives the command string directly).

#### Standard input of PowerShell on Windows

PowerShell decodes standard input (`$input`) using the console input code page at process startup; changing `[Console]::InputEncoding` inside the script does not affect `$input`.  
Therefore, `backscratcher` allocates a hidden console with input and output code pages set to 65001 (UTF-8) and starts PowerShell attached to that console, allowing arbitrary Unicode text in `stdin` regardless of the target's system code page.

Table: Standard input of PowerShell on Windows

| Condition | Default `stdin_charset` | Console used by PowerShell |
|---|---|---|
| `stdin_charset` omitted or `utf-8` | `utf-8` | `backscratcher` hidden console (65001) |
| `stdin_charset` set to a value other than `utf-8` | Specified value | PowerShell's own console (code page unchanged) |
| `backscratcher` standard I/O is a console (started directly in a terminal) | `system` with `shell`, `utf-8` with `argv` | PowerShell's own console |

- This applies to calls with `shell` set to `powershell` or `pwsh`, and `argv` calls whose first element is `powershell` or `pwsh` (with or without `.exe` or a directory path). `argv` arguments are not modified. `pty` jobs use ConPTY and are unaffected.
- The hidden console is allocated once on the first PowerShell call (approx. 100 ms). When `backscratcher` is started directly in an interactive terminal, no hidden console is created so the user's console code page is not modified.
- `cmd` and other native binaries run in their own consoles (OEM code page).
- On non-English systems (such as Japanese Windows), PowerShell running in the code page 65001 console and native commands spawned from it may emit English diagnostic messages (Windows falls back to English when the console code page cannot represent the UI language).

### Starting with argv

With `argv`, the executable is started directly without a shell (`PATH` is searched, and on Windows arguments are escaped using standard MSVC rules).

### Environment variables and standard input

Child process environments are composed from the `backscratcher` environment, session environment, automatic proxy and DNS settings, `--unset-env` filtering, and call `env`, in that order. `env_init` itself does not use the session environment; each setup starts from the original `backscratcher` environment. For `argv`, the executable name is resolved using the composed child environment's `PATH` (`PATHEXT` on Windows as well).

When `stdin` is omitted, standard input is connected to `/dev/null` (or `NUL` on Windows); child processes never inherit the standard input or output of `backscratcher` itself (the MCP transport channel).

### Capturing a session environment

`env_init` runs the `backscratcher` writer immediately before and after the setup command in the same shell and stores the environment diff. The writer requires both `BACKSCRATCHER_ENV_CAPTURE` and a fixed argument, either `__capture-env-before` or `__capture-env`. Requiring both prevents a nested `backscratcher` that inherited the environment variable from acting as the writer accidentally. The executable and output paths are passed through environment variables to avoid shell-specific path quoting.

The writer emits nothing on standard output and creates `before.json` and `after.json` in a `backscratcher-envcapture-*` temporary directory accessible only to the owner. Files use `O_EXCL` and mode 0600; the read limit is 8 MiB. The JSON has `version: 1`, an environment object `env`, and `skipped`, the count of entries omitted for invalid UTF-8. The directory is removed after normal completion and may remain if `backscratcher` is forcibly terminated.

The diff ignores names starting with `=`, `PWD`, `OLDPWD`, `SHLVL`, `_`, `BACKSCRATCHER_ENV_CAPTURE`, `BACKSCRATCHER_ENV_CAPTURE_EXE`, `PSModulePath`, and `PSExecutionPolicyPreference`. This avoids carrying shell-maintained and capture variables into later processes. Names are compared case-insensitively on Windows and case-sensitively on Linux. Because the baseline is captured after shell startup, variables added during startup are not included.

`cmd` calls the writer on one line using `%BACKSCRATCHER_ENV_CAPTURE_EXE%`; PowerShell and sh put the calls on separate lines. A non-zero setup result or a missing after-capture leaves the prior diff unapplied. Only environment variables are retained; the working directory and shell functions do not carry over. See [Session environment](session-env.md) for specification and limitations.

### How processes are ended

On timeout, cancellation, `job_stop` (`kill`), or `backscratcher` exit, commands are killed together with their descendant processes. A process that a command started in the background (`server &`, for example) keeps running after the command ends while connected, and is killed when the connection ends.

Table: How processes are ended

| OS | Termination method | Processes that can escape |
|---|---|---|
| Linux | Started in a new process group (a new session for `pty`), which is recorded; `SIGKILL` is sent to the entire process group (every process of the session for `pty`). When the connection ends and on `job_stop` of a job that has ended, processes left in the recorded groups are killed too | Processes that moved to a different process group or session via `setsid`, etc.; root processes left after the `sudo` in a job has ended |
| Windows | The process is terminated with `TerminateProcess`, then its descendants (processes created after their parent that still name that parent once opened) are found in Toolhelp snapshots and terminated. The handles of the terminated processes stay open until the whole tree has been terminated, so their IDs cannot be given to other processes in the meantime | Descendant processes orphaned from the tree because their parent exited first (terminated by the Job Object when `backscratcher` exits) |

On macOS, a `pty` job is also ended through its first process group only, not every process of its session. A group ID may be given to another process once every process of the group has exited, so the record drops groups found empty; if an ID is reused before that, `SIGKILL` may reach an unrelated process.

Commands of `exec_sudo` and of administrative tools given `sudo` run as root, so the user running `backscratcher` cannot signal them. At a timeout or a cancellation, `backscratcher` therefore ends the whole group with `kill -KILL -- -<group>` run with the same authentication as the command (`sudo -A` or `sudo -n`). An `exec_sudo` call still running when the connection ends is ended as at a cancellation, with the same authentication as the command.

A job does not go through `exec_sudo`, so `backscratcher` does not have the password of a `sudo` run inside a job and does not record the job's group as a root group. `job_stop`, the job timeout, and the end of the connection send `SIGKILL` to the job's group (the session for a `pty` job) only with the rights of the user running `backscratcher`, without `sudo`. Root processes started from a running `sudo` end because `sudo` relays the signal or the terminal hangup.

Root processes left after the `sudo` in the job has ended are not ended by `job_stop` or at the end of the connection. Root processes remain in the following cases.

- In a `pty` job with `use_pty` enabled
- When they moved to another session with `setsid` or similar
- In a job without `pty`

In a `pty` job with `use_pty` disabled, they end when the job ends. End the processes that remain with `kill` through `exec_sudo`.

When an `exec_sudo` call with `password` ends and processes are left in its group, the password is kept in memory only (never written to disk) with the recorded group, and only while the group has processes. About every 10 seconds the group is checked, and the record and the password are dropped when it is empty (if already empty when the call ends, nothing is kept).

When the connection ends, a new askpass helper is made from the kept password, the left processes are ended with `kill -KILL -- -<group>` run through `sudo -A`, and the password is dropped (a group without a kept password is ended with `sudo -n`).

A command that has not ended 4 seconds after being killed is no longer waited for: the result reports `left_running: true` and its `pid`. When the kill through `sudo` fails and only `sudo` itself ends, leaving the command in the group, the result also reports `left_running: true`. When `use_pty` of `sudo` is enabled and the command runs in a session of its own, killing the group does not reach it, and it is left running.

For the verification of ending `sudo` commands, see [Verified scope](#verified-scope).

When `backscratcher` itself ends abruptly (`kill -9`, for example), the cleanup above does not run. The following mechanisms end the commands instead.

Table: Mechanisms when backscratcher ends abruptly

| OS | Mechanism | When the mechanism does not work |
|---|---|---|
| Linux | The [group watcher](#group-watcher-linux) sends `SIGKILL` to the recorded groups and sessions. In addition, `PR_SET_PDEATHSIG(SIGKILL)` is set on the direct child | When the watcher cannot be started or has ended early (both log `warning: commands may outlive backscratcher if it is killed`), and when the watcher is killed at the same time. Only the direct child is then guaranteed to end |
| Windows | Places `backscratcher` into a Job Object with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` at startup, which automatically includes all descendant processes | When setting up the Job Object fails (the same warning is logged at startup) |

On Linux, as long as the watcher works, the processes that remain after an abrupt end are those that also remain after a normal exit. The exception is root processes started through a `sudo` that needs a password (see the limitations of the [group watcher](#group-watcher-linux)).

Table: Result after an abrupt end on Linux

| Process run in the background | `pty` job | Pipe job and `exec_run` |
|---|---|---|
| An ordinary process (`cmd &`) | Ends | Ends |
| A process that ignores SIGHUP (`nohup`, for example) | Ends | Ends |
| A background process that job control (`set -m`) placed in another group | Ends | Remains |
| A process that moved to another session with `setsid` | Remains | Remains |

When setting up the Job Object fails, `backscratcher` logs the warning to standard error and keeps starting ([Verified scope](#verified-scope)).

`backscratcher` provides no means to keep what it started running after the session ends. Building daemons or services that keep running after the session ends is out of scope ([Runs only while connected in the User Guide](user-guide.md#runs-only-while-connected)).  
If descendant processes hold the output pipes open after the main command exits, `backscratcher` waits up to 2 seconds before closing the pipes and returning the result.

#### Group watcher (Linux)

`backscratcher --mcp` starts one watcher process when it starts the first command. When the watcher detects the end of `backscratcher`, it ends the recorded groups and sessions, and then ends itself.

```mermaid
sequenceDiagram
    participant S as backscratcher --mcp
    participant W as Group watcher
    participant C as Command
    S->>C: Start
    S->>W: Start with the first command
    S->>W: Tell the recorded groups (pipe)
    Note over S: Ends by kill -9
    S--xW: The pipe closes
    W->>C: SIGKILL to the groups and sessions
    W->>W: End
```

Figure: Flow of an abrupt end

- **Start**: `/proc/self/exe` is started once, with a hidden argument (`__group-watch`), when the first group is recorded. It is the same executable as the running one even after the file was replaced or removed. A connection that runs no command starts no watcher.
- **Detecting the end**: the standard input of the watcher is a pipe whose write end only `backscratcher` holds. The kernel closes the pipe however `backscratcher` ends, so no polling and no comparison of process IDs is needed. The write end is close-on-exec, and neither commands nor the watcher inherit it.
- **What is sent**: only the addition and removal of groups, in the order in which the record changes. A write never waits: when the pipe is full, the watcher is taken to be stuck. On a normal exit, the removal of each group is sent once the group has been killed, and the pipe is closed last. If `backscratcher` is killed in between, the watcher ends the remaining groups.
- **How it ends them**: with the same code as `backscratcher` (`proc.Groups`).
- **Independence**: the watcher runs in a session of its own and ignores SIGHUP, SIGINT, and SIGTERM. Its standard output and standard error are `/dev/null`, and it closes the other descriptors `backscratcher` was started with, so it does not keep an SSH session open. Its environment holds only `PATH`.
- **Name**: the process name is `bs-group-watch`, so `pkill -9 backscratcher` and `killall -9 backscratcher` do not stop it. The arguments column of `ps` shows `bs-group-watch __group-watch backscratcher[<process ID>]`, which tells the `backscratcher` it belongs to.
- **Failure**: when the watcher cannot be started, ends early, or cannot be written to, `warning: commands may outlive backscratcher if it is killed: <reason>` is logged once to standard error, and `backscratcher` goes on without a watcher. It is not started again. Commands do not fail.
- **When it is enabled**: only when an executable that calls `proc.ServeGroupWatch` at the start of `main` sets `WatchGroups` of `server.Session`. An executable that does not call `ServeGroupWatch`, such as a test binary, cannot be started as the watcher.

The `sudo` password is not given to the watcher, so that the secret is kept in no more places than before. The watcher ends root processes left by `exec_sudo` only with `sudo` without a password (`sudo -n`).

The limitations of the watcher are as follows.

- Root processes started through a `sudo` that needs a password remain after an abrupt end (a normal exit ends them with the kept password).
- When the watcher is killed with `SIGKILL` at the same time (`pkill -9 -f backscratcher`, for example), processes other than the direct child may remain.
- When `backscratcher` ends abruptly in the very short time between starting a command and telling its group, only the direct child ends.
- The possibility that a group ID is reused is the same as on a normal exit.

For the verification of an abrupt end, see [Verified scope](#verified-scope).

## Maintaining the code-server injection skill

The scripts in `.agents/skills/backscratcher-code-server/` are adapted from `download`, `install`, `start`, `uninstall`, and shared helpers in [code-server-launcher](https://github.com/Hondarer/code-server-launcher) (MIT License) with the following changes for `backscratcher` (for user documentation, see [Injecting code-server](code-server.md)):

- Added Linux arm64 support and fixed the bind address to `127.0.0.1`
- Removed dependencies on `python3`, `openssl`, `ss`, and `curl` on Linux targets to support minimal closed-network environments
- Suppressed printing the password to standard output so it never enters the agent conversation history
- Renamed the installation directory to `backscratcher-code-server` to avoid colliding with `code-server-launcher`
- Applied default settings and extensions on the initial install (`defaults/` matches the defaults in `code-server-container`)
- Registered installed Language Packs in the language pack list and set the display language with `install --locale` (`scripts/lib/language-packs.mjs`), so code-server shows the chosen language from the first start even offline

Keep script comments and output in English using ASCII characters only so Windows PowerShell 5.1 can read the scripts without a UTF-8 BOM.

The skill's automated tests are those in the following table and the tests of the version range check described after it. None of the shell tests in the table uses the network.

Table: Automated tests of the code-server skill

| Test | What it checks | Run in CI |
|---|---|---|
| `node --test .agents/skills/*/tests/*.test.mjs` (Node.js required) | The skill Node.js tests | `skills` job |
| `bash .agents/skills/backscratcher-code-server/tests/extensions.test.sh` (a stub replaces the code-server command line) | The default extension record | `skills` job (Oracle Linux 8, 9, and 10 containers) |
| `bash .agents/skills/backscratcher-code-server/tests/install-prune.test.sh` (a fake archive holds a stub code-server) | `install.sh --prune`, the archive deletion after install, and the scope of `uninstall.sh --purge` | `skills` job (Oracle Linux 8, 9, and 10 containers) |
| `no-proxy.test.sh` | The `NO_PROXY` setting on Linux | `skills` job (Oracle Linux 8, 9, and 10 containers) |
| `no-proxy.test.ps1` | The `NO_PROXY` setting on Windows | `skills-windows` job |
| `config-acl.test.ps1` | The creation of the configuration file and its ACL by `install.ps1` | `skills-windows` job |

The other behavior of `install.ps1` (including `-Prune`) and the behavior of `uninstall.ps1` have no automated test and are unverified (PSScriptAnalyzer only).

Some of the Node.js tests check that the documents match the settings.

- **`version-consistency.test.mjs`**: Takes `version.env` as the definition and checks the versions and archive SHA-256 values in `scripts/linux/remote-dns/manifest.json`, that `SKILL.md` does not hard-code the versions, and that the port ranges and globs in `SKILL.md` match the range.
- **`backscratcher-vscode-remote-ssh/tests/options-doc.test.mjs`**: Checks that the `BSVR_*` settings the environment can override and the `OUT_DIR` argument of `fetch` are written in `SKILL.md`.

`node --test .agents/skills/*/tests/*.test.mjs` does not fail on Windows. `remote-dns.test.mjs` is Linux-only (it uses `process.getuid` and POSIX permissions), so on `win32` it is skipped with `node:test` skip and the skip is shown in the output.

The `engines.vscode` range check has two implementations: `satisfies` in `resolve_extensions.py` (Linux and macOS clients) and `Test-EngineRange` in `download.ps1` (Windows clients). Both are tested from one table, `.agents/skills/backscratcher-code-server/tests/engine-range-cases.json` (range, version, expected result). In both tests, a failure gives exit code 1.

- **`satisfies`**: Run `python3 .agents/skills/backscratcher-code-server/tests/engine-range.test.py`.
- **`Test-EngineRange`**: Run `powershell -NoProfile -File .agents/skills/backscratcher-code-server/tests/engine-range.test.ps1` (`pwsh` also works). It uses no additional module such as Pester. To use the functions without running `download.ps1`, it extracts `Test-EngineRange` and its helper functions from the syntax tree and defines them.

When you change the table, confirm that both implementations return the same result.

Of the shell tests of the connect skill (`.agents/skills/backscratcher-connect/tests/*.test.sh`), those in the following table use stubs that stand in for the target with a shell of the machine that runs the test, and use no network.

Table: Shell tests of the connect skill that use stubs

| Test | What it checks |
|---|---|
| `remote.test.sh` | Route parsing and quoting (nested hops, containers, `BACKSCRATCHER_SSH_OPTS`, `BACKSCRATCHER_SSH`) |
| `detect.test.sh` | The detection of the target's OS and CPU |
| `deploy.test.sh` | The validation of the target path, cut-off transfers, and the placement of the adapter |
| `deploy-targets.test.sh` | The PowerShell commands for a Windows target and the switch between default paths |
| `target.test.sh` | The path and version checks |
| `status.test.sh` | The versions shown for the local side, `bin/`, and the target |
| `uninstall.test.sh` | What is removed with and without `--purge` |
| `probe.test.sh` | The replacement with `--args-b64` |

`go test ./cmd/backscratcher` runs these tests (skipped without `sh`), and the CI `skills` job also runs them in Oracle Linux 8, 9, and 10 containers.

`probe.test.sh` uses the executable in `BACKSCRATCHER_BRIDGE` as the local `backscratcher`, and builds one into a temporary directory with `go build` when it is unset. The CI `skills` job passes a build made on the runner to the containers read-only and names it in `BACKSCRATCHER_BRIDGE`.

`.agents/skills/backscratcher-connect/tests/docker-engine.test.sh` checks a connection through Docker Engine.

- **Setup**: On a Linux amd64 or arm64 host it starts a `debian:stable-slim` container and copies the same binary to `/tmp/backscratcher` with `docker cp`.
- **Checks**: It calls `exec_run` and `fs_read` after `backscratcher session start --detach -- docker exec -i <container> /tmp/backscratcher --mcp --allow-write` (it does not pass `-t`).
- **Runtime**: `go test` does not run it. The CI `skills` job (`ubuntu-latest` and `ubuntu-24.04-arm`) runs it after `docker version`. Pulling the image uses the network.

`.agents/skills/backscratcher-connect/tests/kubectl.test.sh` checks a connection through kubectl. Its argument is the path of the built Linux `backscratcher`.

- **Setup**: On a Linux amd64 or arm64 host it creates a kind cluster (with a private `KUBECONFIG` in a temporary directory, so the user's `~/.kube/config` is not used). It starts a Pod of `debian:stable-slim` (which has `tar` and a shell) and copies the same binary to `/tmp/backscratcher` with `kubectl cp`. It deletes the cluster on exit, on success and on failure.
- **Checks**: It calls `sys_get_info` (the OS and architecture match the host), `exec_run`, and `fs_read` after `backscratcher session start --detach -- kubectl exec -i <pod> -- /tmp/backscratcher --mcp --allow-write` (it does not pass `-t`). It prints the versions of kind, the `kubectl` client, and the Kubernetes server.
- **Runtime**: `go test` does not run it. Only the CI `skills` job on `ubuntu-latest` runs it. If kind is not on the runner, the job downloads the pinned release (`v0.33.0`) and checks its SHA-256 against the checksum the release publishes. Pulling the images uses the network.

`.agents/skills/backscratcher-connect/tests/remote-dns-musl.test.sh` checks remote-dns on an Alpine (musl) target. Its argument is the path of the built Linux `backscratcher`.

- **Setup**: On a Linux amd64 or arm64 host, it starts a `node:24-alpine` container with `--network none` and copies the binary in with `docker cp`.
    - `BACKSCRATCHER_TEST_MUSL_IMAGE` overrides the image. If pulling the default image fails and `CI` is unset, it falls back to `alpine:latest` and skips the Node.js check.
    - As a name only the client can resolve, when `CI` is set it adds `192.0.2.55 bs-dns-only.example.test` to the host's `/etc/hosts` (when writable or `sudo -n` works). When `CI` is unset, or the name cannot be added, it uses the host's own name.
- **Checks**: It starts the target as root with the following command.

    ```sh
    backscratcher session start --detach --remote-dns -- docker exec -i <container> \
      /tmp/backscratcher --mcp --remote-dns --remote-dns-listen 127.0.0.1:53 --remote-dns-configure
    ```

    It verifies the following.

    - Before the session: the container cannot resolve the name.
    - State after startup: `/etc/resolv.conf` points at `127.0.0.1`, the result of `sys_get_info` has `remote_dns_adapter_error` and `remote_dns_configured`, and `notice` of `dns_status` says that the target runs without the adapter.
    - Name resolution after startup: a `CGO_ENABLED=0` Go program, Node.js `dns.resolve4`, and busybox `nslookup` resolve the name (success lines are `ok   remote-dns: ...`).
    - After exit: `/etc/resolv.conf` is restored.
- **Runtime**: `BACKSCRATCHER_TEST_RUNTIME` (`docker` or `podman`) selects the container command. `go test` does not run it; the CI `skills` job (`ubuntu-latest` and `ubuntu-24.04-arm`) runs it after `docker-engine.test.sh`. When `CI` is set, missing prerequisites (no Docker or Go, failed image pull) fail the test; otherwise it skips with a message. Pulling the image uses the network.

`.agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh` checks connection and deployment over SSH. Its arguments are the path of the built `backscratcher` and, optionally, the path of the name resolution adapter for the host architecture (`libbackscratcher_dns-linux-<arch>.so`).

- **Setup**: On a Linux amd64 or arm64 host, it builds Oracle Linux 10 and Debian 13 images with OpenSSH server and client and publishes each container's sshd on a free port of `127.0.0.1`. The test key, `known_hosts`, and ssh configuration file live in a temporary directory and are passed with `ssh -F` and `BACKSCRATCHER_SSH_OPTS`, leaving the user's `~/.ssh` untouched. Container DNS is set to `127.0.0.1` (unanswered) to block external DNS. The skill is copied into the temporary directory with the binary and adapter in `bin/`.
- **Deployment and route checks**: It checks the deployment scripts, the number of SSH connections, and the delivery of option values over each route.
    - Deployment: Over direct SSH to bash on Oracle Linux 10, it runs `detect.sh`, `deploy.sh`, `status.sh`, `probe.sh`, and `deploy.sh --persistent`, `status.sh --persistent`, and `uninstall.sh --persistent`.
    - Number of connections: A counting wrapper in `BACKSCRATCHER_SSH` counts the SSH connections. `detect.sh`, `deploy.sh`, and `probe.sh` together open at most five on first deployment and at most four when up to date. Linux `deploy.sh` runs three remote commands: prepare, transfer, verify.
    - Option values: Across Oracle Linux 10 direct (bash, zsh) and nested (bash to zsh with one relay, bash to zsh to zsh with two), and Debian 13 direct (dash) and nested (dash to dash with one relay, dash to dash to dash with two), it runs `deploy.sh` and checks that `probe.sh` passes an `--allow-path` value containing a space, double quote, single quote, dollar sign, and backslash via `--args-b64` and `sys_get_info` reports the same path.
    - Nested routes: They pass `hop,target` (one relay) or `hop,hop,target` (two relays) to `remote.sh`; the user of each hop connects with a temporary key as a separate user on `127.0.0.1` in the same container.
- **Session checks**: On the direct route to bash on Oracle Linux 10, a `backscratcher session start --detach` session checks the following tools and features.
    - `sys_get_info`: the architecture matches the host.
    - `exec_run`, `fs_write` and `fs_read`
    - `transfer_push`: the SHA-256 of a 1 MiB file matches.
    - `env_init`: the variable is visible in the next `exec_run`.
    - `forward_open`: one request reaches a container listener via a local forward.
    - The client HTTP proxy: `curl` in the container sends one request to a local listener, and the event is visible in `proxy_status`.
    - Reconnecting: in a separate session with `--reconnect`, the ssh process is killed. Calls work again over a new ssh process, the last `env_init` is applied again, and the local audit log records the disconnect and the reconnect.
    - remote-dns (with the adapter): a `--remote-dns` session verifies `getent ahosts` (`getaddrinfo`: `localhost.` resolves to `127.0.0.1`, `missing.invalid` does not resolve) and both lookups in `dns_status`. Without the adapter, it is skipped with a message.
- **Cleanup and runtime**: Removes the sessions, containers, and temporary directory at exit. `BACKSCRATCHER_TEST_RUNTIME` (`docker` (default) or `podman`) selects the runtime; `BACKSCRATCHER_TEST_IMAGE` (default `docker.io/library/oraclelinux:10`) and `BACKSCRATCHER_TEST_DEBIAN_IMAGE` (default `docker.io/library/debian:13`) override base images. `go test` does not run it; the CI `skills` job (`ubuntu-latest` and `ubuntu-24.04-arm`) builds the adapter with `make dns-lib` in the same AlmaLinux 8 container as `dns-lib.yml` and runs it. Pulling images and packages uses the network.

`.agents/skills/backscratcher-connect/tests/ssh-windows.test.sh` checks connection and deployment over SSH to a Windows target. It runs from Git for Windows bash with administrator rights (it changes the registry and restarts sshd). Its arguments are the path of the built Windows `backscratcher.exe` and the path of the test private key.

- **Prerequisites**: A running OpenSSH server with the public key registered for the running user (`administrators_authorized_keys` for an administrator user); the CI `ssh-windows` job prepares both in earlier steps. The ssh configuration file and `known_hosts` (built from sshd's host key) are created in a temporary directory, leaving `~/.ssh` untouched.
- **Target shells and direct routes**: Prints versions of Windows, sshd, shells, and client tools, then sets `DefaultShell` in `HKLM\SOFTWARE\OpenSSH` in turn to unset (cmd), Windows PowerShell 5.1, PowerShell 7, and Git for Windows bash (`bin\bash.exe`). For each shell, it checks the following in order.
    - Default shell: It restarts sshd and verifies the login shell prints its expected marker line.
    - Deployment: It runs `detect.sh` (second line `shell=cmd`, `shell=powershell`, or `shell=unknown (<DefaultShell value>)`), `deploy.sh`, `status.sh`, and `probe.sh` from a copy of the skill in a temporary directory.
    - Option values: `probe.sh` also runs with the same `--allow-path` value as `ssh-e2e.test.sh` (`BACKSCRATCHER_PROBE_INFO=1`; passed via `--args-b64` built by the `backscratcher.exe` named in `BACKSCRATCHER_BRIDGE`), confirming `sys_get_info` reports the same path. The only difference allowed is Windows adding a drive letter and converting `/` to `\`.
    - Session: A `backscratcher session start --detach` session verifies `sys_get_info`, `exec_run`, `fs_write` and `fs_read`, `env_init` (seen by the next `exec_run`), and `forward_open` (one request to a local listener on the same machine).
- **Nested route**: Over a nested route through the same sshd twice (`HOST,HOST`; both jump host and target use the configured shell), it runs `probe.sh` against the direct-route deployment and verifies the same `--allow-path` round-trips through `sys_get_info`.
    - The jump host ssh receives a temporary config via `-F` (Windows path with `/` separators) in `BACKSCRATCHER_SSH_OPTS`. The jump host ssh version is logged.
    - The key is a copy of the test key restricted to the running user's ACL, because Windows OpenSSH rejects private keys that other users can read.
- **Cleanup**: `uninstall.sh` removes the deployment before moving to the next shell.
- **Results and env vars**: A failure in one shell or on the nested route does not stop remaining checks; at the end, direct and nested results (`PASS`, or `FAIL` with the reason) are summarized per shell. `DefaultShell` is restored on exit. `BACKSCRATCHER_TEST_SHELLS` (default `cmd powershell pwsh bash`) selects shells and order, and `BACKSCRATCHER_TEST_PORT` (default `22`) sets the sshd port. `go test` does not run it.

`.agents/skills/backscratcher-connect/tests/ssh-windows-space.test.sh` checks deployment to a Windows user whose name contains a space. Its arguments and requirements are those of `ssh-windows.test.sh`.

- **Setup**: The script creates the local user `BS Test` with its profile and authorizes the same test key in `~/.ssh/authorized_keys` (with a restricted ACL). It removes the user and the profile on exit and leaves the default shell of sshd unchanged.
- **Checks**: Over SSH as that user, it runs `detect.sh`. Then it runs `deploy.sh`, `status.sh`, `probe.sh` and `uninstall.sh`, both with the default locations and with `--persistent`. It checks that the deployed path is a short-name path without spaces (it contains `~`).
- **Runtime**: The CI `ssh-windows` job runs it after `ssh-windows.test.sh`. When it cannot create the user or its profile, when the profile has no short name, or when SSH logon as that user fails, it prints a `SKIPPED` line and a warning, and ends successfully.

To update the bundled code-server version:

1. Update `CODE_SERVER_VERSION`, `CODE_SERVER_VSCODE_VERSION` (the `Code` version in the upstream release notes), and the SHA-256 digests of the three release archives (`linux-amd64`, `linux-arm64`, `windows-amd64`) in `version.env`. When the remote-dns dedicated-copy mode is used, also set `codeServerVersion`, `vscodeVersion`, and `archiveSha256` (`linux-amd64`, `linux-arm64`) in `scripts/linux/remote-dns/manifest.json` to the same values, and regenerate the `sha256` of the files to be replaced and the replacement rules from the new archive. `version-consistency.test.mjs` checks that the versions and archive SHA-256 values match. It does not check the `sha256` of the files to be replaced or the replacement rules, so verify them with `remote-dns.test.mjs` and on a real machine.
2. Verify downloading (`download`), uploading (`transfer_push`), installing (`install`), starting (`start`), port forwarding, and logging in on both Linux and Windows targets (because upstream CI does not test the Windows build of code-server automatically, verify it on Windows for every release).
3. Update the version numbers documented in `docs/ja/code-server.md` and `docs/en/code-server.md`.


### Checking the UI in a browser (Chrome for Testing on WSL)

On a WSL2 development machine, you can start Chrome for Testing through WSLg to inspect code-server while seeing the same screen as the user.

1. Start Chrome for Testing with CDP enabled, opening `http://127.0.0.1:<forwarded port>/` obtained from port forwarding (`forward_open`).

   ```bash
   chrome --ozone-platform=x11 --remote-debugging-port=9222 --remote-debugging-address=127.0.0.1 \
     --user-data-dir=<working directory>/cft-profile --no-first-run --no-default-browser-check \
     --window-size=1400,900 --window-position=40,40 http://127.0.0.1:<forwarded port>/
   ```

2. The user enters the code-server password and completes GitHub authentication directly in this window (the agent does not read the password).
3. The agent attaches with `chromium.connectOverCDP('http://127.0.0.1:9222')` from `playwright-core` and inspects the UI using page screenshots (`page.screenshot`). Do not take screenshots of the entire Windows desktop, as they can capture secrets in other open windows.
4. When finished, close Chrome and delete the profile in `--user-data-dir` so GitHub sign-in state is not retained.

When connecting to the Windows host via Remote Desktop (`mstsc`), WSLg windows may stop appearing after a reconnect (even though CDP screenshots continue to work). In that case, find the PID of the WSLg `C:\Program Files\WSL\msrdc.exe` process (with `/wslg` in its arguments) using `tasklist.exe /FI "IMAGENAME eq msrdc.exe"` and restart it with `taskkill.exe /F /PID <PID>` (run `wsl --shutdown` only if that does not recover the display).

### Shell helpers shared by the skills

The POSIX sh helpers shared by three skills (`backscratcher-connect`, `backscratcher-code-server` and `backscratcher-vscode-remote-ssh`) are `die`, `require_cmd`, `sh_quote`, `plain_word`, `hop_quote`, `sha256_of`, `sha256_verify`, `free_kib`, `free_mib`, `require_proc` and `proc_pids`. Their source of truth is `scripts/skill-lib/posix.sh` in the repository root.

- **Copies**: A skill is distributed on its own, so each skill carries a copy with the same content as `scripts/lib/posix.sh`, and its scripts source that copy. Do not edit a copy: edit the source and copy it to the three skills.
- **Check**: `go test ./internal/skilllib` checks that every copy is byte-identical to the source and that the list of skills that carry a copy (`skills` in the test) is complete; CI runs it with `go test`.
- **Features used**: The source uses only features that BusyBox and macOS also have, and it does not pass `--quiet` to `sha256sum`. `proc_pids` finds VS Code processes by scanning `/proc` instead of using `pgrep`; `require_proc` stops where `/proc` is not available.

## Maintaining the VS Code Remote - SSH skill

The scripts in `.agents/skills/backscratcher-vscode-remote-ssh/` are split into client scripts (`scripts/client/`, sh and PowerShell) and target scripts (`scripts/linux/`, POSIX sh). Keep comments and output in English using ASCII characters only.

- Do not widen the scope of what is stopped and deleted beyond the following, so that other VS Code installations of the same user (an ordinary Remote - SSH connection, Remote - WSL and so on) are left alone.
    - Processes to stop: Only processes whose command line starts with `$HOME/.vscode-server`, and the terminal shells started from them, that have the environment variable mark `BACKSCRATCHER_VSCODE_SKILL=1` (passed by the skill's sshd with `SetEnv`) in `/proc/<PID>/environ` (`skill_pids` in `common.sh`). A terminal shell is told by the form `bash --init-file`, or by having `TERM_PROGRAM=vscode` and leading a session with a controlling terminal, except in `tmux` or `screen` (`TMUX` or `STY` is set) (`skill_terminals`). Processes without the mark (`other_pids`) are treated as a server the user started with an ordinary Remote - SSH connection and are never stopped.
    - Versions to delete: Only those that have the `place.sh` wrapper `code-<commit>`.
    - `code-*` and `vscode-*` in the temporary directory (`TMPDIR`, default `/tmp`): Removed only when no process of `$HOME/.vscode-server` remains.
- Version pinning relies on the environment variable `VSCODE_CLI_INITIAL_AH_VERSION` in the wrapper `~/.vscode-server/code-<commit>` written by `place.sh`. If a VS Code update stops honoring it, `status.sh` warns.

`tests/require.test.sh` checks that `status.sh` stops with `command not found` where `ps` is missing, and that `place.sh` does not need `pgrep`, `pkill`, or `ps`. It starts and stops no process, so it needs no container. `go test ./cmd/backscratcher` runs it on Linux only (skipped without `sh`).

`tests/scripts.test.sh` checks the other behavior. It uses fake distributions and a fake sshd, without network access. Run it in a disposable container because `cleanup.sh` stops processes; the CI `skills` job runs it the same way in Oracle Linux 8, 9, and 10 containers:

```sh
podman run --rm --network none --user 1000:1000 --entrypoint sh \
  -v "$PWD/.agents/skills/backscratcher-vscode-remote-ssh:/skill:ro,Z" IMAGE /skill/tests/scripts.test.sh
```

`IMAGE` is a Linux image with `sh`, `tar`, `gzip`, `sha256sum`, `pgrep`, and `ssh-keygen`. Verified with Oracle Linux 8, 9, and 10 images.

## Failure classification and paging benchmarks

Use `internal/failure` at the point where the cause is known. Preserve it before redaction. Avoid parsing messages or recommending retries when dispatch is uncertain. Use `failure.Errorf` (`retry=no`) for a refusal that changes nothing and that the same request cannot pass, and `failure.Temporary` (`retry=yes`) for a refusal before execution that waiting can resolve. A tool whose handler checks destinations or paths itself implements `HandlerChecks` on its input type, so that `capabilities` reports the condition. Ordinary paging is successful.

Run `go test ./internal/tools -run '^$' -bench '^BenchmarkPageWalk$' -benchmem` for 16-item pages across 32 directories of 32 files each. Compare time, allocated bytes, allocations and visited entries. Modification-time order still scans candidates even when retaining only the top entries.

## Verified scope

The verification of how processes end ([How processes are ended](#how-processes-are-ended)) is as follows.

Table: Verification of ending sudo commands

| Target | Status | Method and environment |
|---|---|---|
| Paging benchmark | Verified | Automated tests (WSL, Oracle Linux 8.10, amd64, glibc 2.28, Go 1.27.5) |
| Ending root commands of `exec_sudo` at a timeout, a cancellation, and the end of the connection | Verified | Automated tests (CI `ubuntu-latest`, `macos-latest` (`macos-26-arm64`, arm64), and `macos-26-intel` (amd64 macOS); `sudo` without a password) |
| Ending at a timeout and a cancellation with `sudo` that needs a password (kill with `sudo -A`) | Verified | Automated tests (CI `sudo` job: sudo-rs 0.2.13 on ubuntu-latest and traditional sudo (Sudo version 1.9.15p5) on ubuntu-24.04, a user whose sudo asks for the password, `timestamp_timeout=0` in sudoers) |
| Ending at a timeout and a cancellation of `exec_sudo` with `use_pty` enabled | Verified | The same runs with `Defaults:bstest use_pty` and with `Defaults:bstest !use_pty` added to sudoers (sudo-rs 0.2.13 on ubuntu-latest and traditional sudo (Sudo version 1.9.15p5) on ubuntu-24.04). Before each run, the job checks by behaviour that the settings apply (`sudo -n` fails right after `sudo -A`; in a pseudo-terminal, the terminal names outside and inside `sudo` differ with `use_pty` enabled and are the same with it disabled) |
| Reporting `left_running` (when the kill fails) | Verified | Automated tests (with the kill replaced by a command that does nothing): CI `ubuntu-latest` (`sudo` with and without a password), `macos-latest` (`macos-26-arm64`, arm64), and `macos-26-intel` (amd64 macOS) |
| Ending an `exec_sudo` call in progress at the end of the connection, with `sudo` that needs a password | Verified | Automated test (`TestSudoConnectionEnd`, closing the server's standard input). CI `sudo` job (sudo-rs 0.2.13 on ubuntu-latest and traditional sudo (Sudo version 1.9.15p5) on ubuntu-24.04, with `use_pty` disabled and enabled). The root command ended within 50 milliseconds of the end of the connection |
| Ending processes left after the call ended, at the end of the connection, with `sudo` that needs a password | Verified | Automated test (`TestSudoLeftoverAtConnectionEnd`, which fails when the left process is still running after 10 seconds). The `sudo` job of CI (sudo-rs 0.2.13 on ubuntu-latest and traditional sudo (Sudo version 1.9.15p5) on ubuntu-24.04, with `use_pty` disabled and enabled). Handling of the kept password is checked by unit tests that need no password |
| `sudo` started from a `pty` job, with and without `use_pty` | Verified | Automated test (`TestSudoFromPTYJobIsStopped`). CI `sudo` job (sudo-rs 0.2.13 on ubuntu-latest and traditional sudo (Sudo version 1.9.15p5) on ubuntu-24.04, a user whose sudo asks for the password, without and with `use_pty`) |
| Root processes left after the `sudo` in a job has ended (not ended by `job_stop` or at the end of the connection) | Verified | Local rootless Podman 4.9.4 containers (traditional sudo (Sudo version 1.9.15p5) on ubuntu:24.04 and sudo-rs 0.2.13 on ubuntu:26.04; a user whose sudo asks for the password, `timestamp_timeout=0`, `use_pty` disabled and enabled). In `pty` jobs (`sudo sh -c 'sleep 600 & exit 0'` and one using `setsid`) and in a job without `pty` (`sudo -S`), whether the root process was still running 10 seconds after the job ended, after `job_stop`, and after the end of the connection. The cases in which root processes remain are those listed under "Root processes remain in the following cases" in [How processes are ended](#how-processes-are-ended) |

Table: Verification of a Job Object setup failure

| Target | Status | Method and environment |
| --- | --- | --- |
| Logging the warning and continuing to start when the Job Object setup fails (the server answers MCP `initialize`) | Verified | Automated test (`TestRunContinuesWhenKillChildrenOnExitFails`; the setup function is replaced with one that always fails; runs on every OS) |
| The path where the Job Object setup really fails on Windows | Unverified | No reliable way to cause the failure (Windows 8 and later allow nested Job Objects) |

Table: Verification of an abrupt end (Linux)

| Target | Status | Method and environment |
| --- | --- | --- |
| Every row of the table "Result after an abrupt end on Linux" in [How processes are ended](#how-processes-are-ended) (`pty` and pipe jobs) | Verified | Automated test (`TestAbruptEndOfJobs`, which sends `SIGKILL` to a real `backscratcher --mcp`). CI `ubuntu-latest` (amd64) and `ubuntu-24.04-arm` (arm64), Oracle Linux 8.10 on WSL2 (Linux 6.18, amd64), Go 1.27.5 |
| The child and grandchild of an `exec_run` in progress, and a process left by an `exec_run` that has returned, end | Verified | Same as above (`TestAbruptEndOfExecRun`) |
| The watcher does not remain after a normal exit (end of standard input, SIGTERM) or an abrupt end | Verified | Same as above (`TestGroupWatcherEndsWithServer`) |
| The watcher is not started before a command runs, and only one is started | Verified | Same as above (`TestGroupWatcherStartsWithFirstCommand`) |
| When the watcher cannot be started, ends early, or stops reading, one warning is logged and commands run | Verified | Same as above (`TestGroupWatcherCannotStart`, and `TestGroupWatchCannotStart`, `TestGroupWatchKilled` and `TestGroupWatchStuck` in `internal/proc`) |
| The watcher and commands do not inherit each other's pipes or the standard input and output of `backscratcher` | Verified | Same as above (`TestGroupWatcherDescriptors`) |
| When `backscratcher` ends abruptly during its normal cleanup, the remaining groups end | Verified | Same as above (`TestGroupWatchTakesOverKillAll` in `internal/proc`, which closes the pipe during the cleanup) |
| A root process left by `exec_sudo` ends, with `sudo` that needs no password | Verified | Same as above (`TestAbruptEndOfExecSudo`), and local rootless Podman 4.9.4 containers (traditional sudo (Sudo version 1.9.15p5) on ubuntu:24.04 and sudo-rs 0.2.13 on ubuntu:26.04) |
| A root process left by `exec_sudo` remains, with `sudo` that needs a password | Verified | The same containers as in the previous row (`timestamp_timeout=0`): the root process was still running 10 seconds after the abrupt end. That the watcher receives no password and uses only `sudo -n` is checked by automated tests (`TestGroupWatchUsesSudoWithoutPassword` and `TestGroupWatchFollowsTheRecord` in `internal/proc`) |
