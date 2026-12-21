# Restrictions (policy)

The administrator can restrict backscratcher via command-line flags. Without `--allow-write`, the target is read-only; with `--allow-write` and no other policy flags, tools run with the host user's full permissions. Read the restrictions in effect with `sys_get_info` (`tool_groups`, `restrictions`, and top-level `deny_private: true` only when that option is on; the key is absent when it is off) or with `help_get` when the topic is omitted (`overview`) or set to `limits`. Those `help_get` results start with this host's table. This topic explains the flags only and does not include that table.

| Flag | Effect |
|---|---|
| `--tools` | Exposes only the listed tool groups (`files`, `search`, `exec`, `net`, `admin`) or individual tools. |
| `--allow-write` | Exposes mutating tools and allows write transfers. Without it, `net_request_http` allows only `GET`, `HEAD`, and `OPTIONS` without `save_to`, and `net_exchange` cannot send. |
| `--allow-path`, `--allow-read-path` | Limits file tools to the listed directories (`--allow-read-path` is read-only). Symlinks are resolved before checking. |
| `--allow-command` | Permits only the listed executables (`argv[0]` with a directory must match what `PATH` finds for that name). Shell commands require the shell itself to be allowed; use `argv` to run allowed binaries directly. |
| `--deny-command` | Rejects matching command lines. Checks only the launched command, not `stdin` or `job_write` input. |
| `--allow-host` | Limits network tools to listed hosts, CIDR ranges, ports, or Unix sockets. |
| `--deny-private` | Blocks loopback, link-local (including instance metadata), private, and unspecified addresses for network tools (including `net_request_http` redirects), local forwards, and SOCKS5. Off by default; deny wins over allow. See details below. |
| `--unset-env` | Removes specified environment variables (such as secrets) before starting commands. |
| `--confirm` | Requires user approval via MCP elicitation for matching tools (fails if the client lacks elicitation). Write/change approvals bind to target state. See details below. |
| `--redact` | Replaces detected secrets (keys, tokens, passwords) in tool results with `[REDACTED]`. Do not write `[REDACTED]` back into files. See base64 caveat below. |

- **`--deny-private` details:** Blocks `127.0.0.0/8`, `::1/128`, `169.254.0.0/16`, `fe80::/10`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`, `0.0.0.0/8`, and `::/128`. Permitted host names are still refused if any resolved or connected address falls in those ranges. Child processes of `exec_run` and other command tools are not restricted. When enabled, `sys_get_info` sets top-level `deny_private: true` and lists `Denied private destinations` in `restrictions` (omitted when off).
- **`--confirm` and identity checks:** For `fs_write`, `fs_edit`, `fs_mkdir`, `fs_chmod`, `fs_move`, the destination of `fs_copy`, `fs_symlink`, `fs_remove`, and `save_to` of `net_request_http`, elicitation binds to existence, kind, identity, and (for regular files/symlinks) size, modification time, and link text. If targets change before retry, it returns `the target <path> changed while waiting for confirmation; call again to confirm the current target`. With or without `--confirm`, identity is re-checked right before the operation; a change returns `the target <path> changed after it was checked; nothing was changed`.
- **`--redact` and base64:** `fs_read` with `content_encoding: base64`, `net_request_http` (base64 response bodies), `net_exchange` (base64 received data), and `reg_read` (binary values) are screened and refused if the returned bytes match a secret pattern, because base64 cannot be masked (for `fs_read`, on every path: direct call, `bridge`, or `session`). Ranges splitting a pattern are not detected.

Rejected calls fail with a `policy:` error naming the violated rule. Do not bypass policy (e.g. using a shell command to read a blocked path); ask the user instead.

- **`env_init`:** Follows `exec_run` command and path rules (`cwd` checked; under `--allow-command`, the shell must be allowed, and the original setup command is checked before the capture wrapper is added). `env_init` and per-call `env` reject changes to `PATH` and other loader, shell-startup, or interpreter variables (commands keep the baseline `PATH`, and `argv[0]` must match what that baseline resolves).
- **`--unset-env`:** Applies to both the setup process and later commands after the session environment is applied; a setup script cannot restore a removed variable for later commands.
- **Startup initialization (`--init-command`):** Administrator configuration exempt from `--tools`, `--allow-write`, `--confirm`, `--allow-command`, `--deny-command`, and path restrictions, though `--unset-env` and `--redact` still apply. If `env_init` and `env_clear` are not exposed, a failed startup initialization requires restarting backscratcher.
