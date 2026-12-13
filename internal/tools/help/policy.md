# Restrictions (policy)

The administrator can restrict backscratcher via command-line flags. When no policy flags are set, all tools operate with the full permissions of the host user. Active restrictions appear in `sys_get_info` (`tool_groups`, `restrictions`) and at the top of `help_get`. `--deny-private` is also reported as the top-level field `deny_private` (true when on, omitted when off).

| Flag | Effect |
|---|---|
| `--tools` | Exposes only the specified tool groups (`files`, `search`, `exec`, `net`, `admin`) or individual tools; all others are omitted. |
| `--read-only` | Exposes only non-mutating tools. Restricts `net_request_http` to `GET`, `HEAD`, and `OPTIONS`, and disables sending in `net_exchange`. |
| `--allow-path`, `--allow-read-path` | Restricts file tools to the listed directories (`--allow-read-path` permits read-only access). Symbolic links are resolved before checking. |
| `--allow-command` | Permits only the listed executables (an `argv[0]` with a directory must be the file PATH finds for that name). Shell commands require the shell itself to be allowed; pass `argv` to invoke an allowed executable directly. |
| `--deny-command` | Rejects command lines matching the specified pattern. Only the launched command is checked, not `stdin` or `job_write` input. |
| `--allow-host` | Restricts network tools to the listed hosts, CIDR ranges, ports, or Unix sockets. |
| `--deny-private` | Refuses connections to loopback, link-local (including the instance metadata service), private, and unspecified addresses: `127.0.0.0/8`, `::1/128`, `169.254.0.0/16`, `fe80::/10`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`, `0.0.0.0/8`, and `::/128`. It applies to the network tools (including redirect targets of `net_request_http`) and to local forwards and SOCKS5 that connect from this host. A permitted host name is still refused when any address it resolves to, or the address actually connected to, is in those ranges. Deny wins over allow. Off by default, so those addresses, static addresses on a closed network, and loopback stay reachable. Connections made by child processes of `exec_run` and the other command tools are not restricted by this flag. When it is on, `sys_get_info` includes a top-level `deny_private` of true and a `restrictions` entry `Denied private destinations` listing the ranges. The field is omitted when the flag is off. |
| `--unset-env` | Removes specified environment variables (such as secrets) before starting commands. |
| `--confirm` | Prompts the user via MCP elicitation to approve each call to matching tools; fails if the client does not support elicitation. |
| `--redact` | Replaces detected secrets (keys, tokens, passwords) in tool results with `[REDACTED]`. Do not write `[REDACTED]` placeholders back into files. `fs_read` with `content_encoding: base64` is screened on every path (a direct call, `bridge`, or `session`) and refused when the bytes it would return match a pattern, because base64 cannot be masked. Reading in ranges that split a pattern is not detected. |

Rejected calls return an error prefixed with `policy:` naming the violated rule. Do not attempt to bypass policy restrictions (for example, by invoking a shell command to read a path blocked by file policy); ask the user instead.

`env_init` follows the `exec_run` command and path restrictions. With `--allow-command`, the selected shell itself must be allowed; the original setup command is checked before the capture wrapper is added. Its `cwd` is checked by the path policy. A changed `PATH` can make a previously allowed command name resolve to a different program, just as with per-call `env` values.

`--unset-env` applies to the setup process and to later commands after the session environment is applied. A setup script cannot reintroduce a variable removed by `--unset-env` for subsequent commands.

Startup initialization (`--init-command`) is administrator configuration: `--tools`, `--read-only`, `--confirm`, `--allow-command`, `--deny-command` and the path restrictions do not apply to it, while `--unset-env` and `--redact` do. When `env_init` and `env_clear` are not exposed, a failed startup initialization cannot be recovered during the connection; backscratcher must be restarted.
