# SSH route proxy

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/ssh-proxy.md](../ja/ssh-proxy.md)) is the single source of truth (SSOT) and takes precedence if they differ.

This document explains how to connect to backscratcher when the SSH connection itself must pass through an authenticated HTTP proxy, such as an environment where users connect using the proxy settings of Tera Term (type "HTTP").  
Set `backscratcher connect` as the `ProxyCommand` of OpenSSH `ssh`: it performs Basic authentication with HTTP `CONNECT` and then relays the SSH traffic.  
Within HTTP proxy features, `backscratcher connect` is compatible with the arguments and environment variables of the `connect` command shipped with Git for Windows.

## Three proxies

The backscratcher documentation and skills distinguish three kinds of "proxy".  
Even when a single Squid or similar server plays multiple roles, each is configured in its own place.

Table: Three proxies

| Term | What it is | Where it is configured | Document |
| --- | --- | --- | --- |
| SSH route proxy | The HTTP proxy that the SSH connection itself passes through (the equivalent of the Tera Term proxy settings) | `ProxyCommand` in the Host block of the client's `~/.ssh/config` | This document |
| Internet proxy | The client-side proxy that `bridge` uses to reach the internet | `HTTP_PROXY`, `HTTPS_PROXY`, and `NO_PROXY` in the environment of `bridge` | [HTTP proxy through the client](client-proxy.md) |
| Target relay proxy | The authenticated proxy that listens on `127.0.0.1` of the target and relays to `bridge` | `--proxy` on `bridge`, `--permit-proxy` on the target | [HTTP proxy through the client](client-proxy.md) |

```mermaid
flowchart LR
    subgraph Client["Client"]
        SSH["ssh<br/>ProxyCommand: backscratcher connect"]
        Bridge["backscratcher bridge"]
    end
    RouteProxy["SSH route proxy"]
    InternetProxy["Internet proxy"]
    subgraph Target["Target"]
        BS["backscratcher --mcp"]
        Relay["Target relay proxy<br/>127.0.0.1"]
        App["Application on the target"]
    end
    Bridge --> SSH
    SSH -->|"CONNECT (Basic authentication)"| RouteProxy
    RouteProxy -->|"SSH"| BS
    App -->|"HTTPS_PROXY"| Relay
    Relay -.->|"SSH stdio"| Bridge
    Bridge -->|"HTTP_PROXY / HTTPS_PROXY"| InternetProxy
    InternetProxy --> Internet["Internet"]
```

Figure: Positions and traffic paths of the three proxies

A request such as "connect through the proxy" does not always make clear which proxy is meant.  
Check the following to distinguish them.

- **SSH route proxy**: Does logging in with SSH from the local machine to the target (or the first jump host) require proxy settings? If you connect with Tera Term using proxy settings, this is the one.
- **Internet proxy**: Does the local machine need proxy settings (such as `HTTP_PROXY`) to reach the internet?
- **Target relay proxy**: Do applications on the target (code-server, CLI coding agents, package managers, and so on) need to reach the internet through the local machine?

## backscratcher connect

### Placement

`backscratcher connect` is a subcommand of the same executable that the client uses for `bridge`, so nothing else needs to be deployed.  
Because `ssh` runs it on the client, do not place it on the target or the jump hosts.

### Usage

```text
backscratcher connect [-d] [-w SECONDS] [--password-file PATH] -H [http://][USER@]PROXY[:PORT] HOST PORT
backscratcher connect -V
```

Table: Arguments of backscratcher connect

| Argument | Description |
| --- | --- |
| `-H [http://][USER@]PROXY[:PORT]` | The SSH route proxy (required). `PORT` defaults to 80. Enclose an IPv6 address in `[...]`. `USER@` ends at the last `@` |
| `-w SECONDS` | Limit from connecting to the proxy until receiving the `CONNECT` response. Defaults to 30 seconds; `0` means no limit. Does not apply after relaying starts |
| `--password-file PATH` | File to read the password from ([Credentials](#credentials)) |
| `-d` | Print diagnostics to standard error. Specify twice to include response headers. Credentials are never printed |
| `-V` | Print the version to standard output |
| `-h`, `--help`, `help` as the first argument | Print the help to standard output |
| `HOST PORT` | The SSH server. Specify `%h %p` in `ProxyCommand`. A `HOST` that contains white space or control characters is an error |

Other `connect` options such as `-S`/`-s` (SOCKS) and `-T`/`-t`/`-c` (TELNET) are not supported and exit as wrong arguments (exit code 2).  
The `-h` of `connect` (read the proxy from the `HTTP_PROXY` environment variable) prints the help in `backscratcher connect`, as in the other subcommands.  
`HTTP_PROXY` configures the internet proxy and is never read by `backscratcher connect`.

### Behavior

1. When a user name is given, the password is obtained before connecting to the proxy. If no password can be obtained, the command exits without connecting.
2. It sends `CONNECT HOST:PORT HTTP/1.1` to the proxy. When a user name is given, `Proxy-Authorization: Basic` is included from the first request.
3. On a 2xx response, it relays bytes unchanged between standard input/output and the proxy. On 407 (authentication failed or required) or any other response, it exits without retrying.

The exit code is 0 on success (when relaying ends), 1 on failure, 2 on wrong arguments, and 5 when Ctrl+C stops the password prompt.  
The reason is printed on a single line to standard error (with a short usage for wrong arguments).  
`ssh` then prints messages such as `kex_exchange_identification: Connection closed by remote host` or `Connection closed by UNKNOWN port 65535`, whose cause is the preceding `backscratcher connect:` line.

## Per-target configuration

Configure the SSH route proxy for each target in a Host block of the client's `~/.ssh/config`.  
`ssh`, the scripts of the `backscratcher-connect` skill, the MCP registration command, and VS Code Remote - SSH all use the same route simply by specifying the Host name.

```text
Host target-a
    HostName 10.0.0.5
    User alice
    ProxyCommand /home/alice/.local/bin/backscratcher connect -H alice@proxy-a.example.com:8080 --password-file /home/alice/.ssh/proxy-a.pass %h %p
    ServerAliveInterval 30

Host target-b
    HostName 10.1.0.7
    User alice
    ProxyCommand /home/alice/.local/bin/backscratcher connect -H bob@proxy-b.example.com:3128 --password-file /home/alice/.ssh/proxy-b.pass %h %p
    ServerAliveInterval 30
```

- **Windows clients**: Use `/` as the path separator for the executable and the password file (for example, `C:/Users/alice/bin/backscratcher.exe` and `C:/Users/alice/.ssh/proxy-a.pass`).
- **Keeping the connection (recommended setting)**: Many proxies close idle `CONNECT` tunnels after a period of inactivity. With `ServerAliveInterval 30` as in the example above, the connection is kept while idle. If the proxy's idle timeout is 30 seconds or less, use a shorter value.
- **Multi-hop routes**: With `ProxyCommand` in the Host block of the first hop, the section from the client to the first hop passes through the proxy for both nested `ssh -T hop1 ssh -T target` and `ProxyJump`. Proxies between later hops are not supported.
- **sshd forwarding settings**: The SSH route proxy section does not use sshd port forwarding, so `AllowTcpForwarding no` does not affect it (hops reached with `ProxyJump` still require forwarding to be allowed).

```text
Host hop1
    HostName 192.0.2.10
    ProxyCommand /home/alice/.local/bin/backscratcher connect -H alice@proxy-a.example.com:8080 --password-file /home/alice/.ssh/proxy-a.pass %h %p
    ServerAliveInterval 30

Host target-behind-hop1
    HostName 10.2.0.20
    ProxyJump hop1
```

## Credentials

The user name and password are determined in the following order of precedence.

Table: Order of credential sources

| Item | Order |
| --- | --- |
| User name | `USER@` in `-H` → environment variable `HTTP_PROXY_USER` → `CONNECT_USER`. If none is set, no authentication is sent |
| Password | `--password-file` → environment variable `HTTP_PROXY_PASSWORD` → `CONNECT_PASSWORD` → terminal prompt |

- **Password file (recommended)**: Each Host block can specify a separate file, allowing different credentials per target. The first line of the file is used as the password (the trailing newline is stripped; UTF-8 and UTF-16LE with a BOM are supported).
- **Environment variables**: Because they apply to the entire process, they cannot specify different passwords per target. If written into an agent's MCP registration (such as `claude mcp add -e`), they remain in plain text in its configuration file.
- **Terminal prompt**: Prompts only when standard error is a terminal. When an agent starts `ssh` for MCP, there is no terminal, so it exits with an error without prompting. This can be used when running `ssh` directly in a local terminal.

Basic authentication sends credentials to the proxy in a form equivalent to plain text.  
Do not write the password in conversations, command lines, or logs.

### Creating a password file

Linux and macOS (creates a file unreadable by other users and writes the password without echoing it):

```bash
(umask 077; IFS= read -rs -p 'proxy password: ' p; echo; printf '%s\n' "$p" > ~/.ssh/proxy-a.pass; unset p)
```

Windows (PowerShell; creates the file under the user profile):

```powershell
$p = Read-Host -AsSecureString 'proxy password'
[IO.File]::WriteAllText("$env:USERPROFILE\.ssh\proxy-a.pass", [Net.NetworkCredential]::new('', $p).Password)
Remove-Variable p
```

By default inheritance, files under `%USERPROFILE%\.ssh\` are accessible only to the user, `SYSTEM`, and `Administrators`.

### Permission check of the password file

Before reading the password file, `backscratcher connect` checks that only the user can use it.  
If the conditions are not met, it exits after printing the reason and how to fix it (`chmod 600` on Linux and macOS, removing access for other users on Windows) to standard error.

Table: Permission conditions for the password file

| OS | Condition |
| --- | --- |
| Linux and macOS | A regular file (not a symbolic link) owned by the user, with no permission for the group or others (mode `600` or `400`) |
| Windows | A regular file (not a symbolic link) owned by the user or `Administrators`, whose allow access control entries name only the user, `Administrators`, `SYSTEM`, and the creator owner (`CREATOR OWNER`). Read-only access for `Users` or `Everyone` is rejected too. Inherited permissions are evaluated the same way |

These conditions prevent other users from both reading and modifying the password.  
Files with mode `644` or `640` on Linux, or files that grant read access to `Users` on Windows, are rejected.  
Restrict the file so that only you can read it, as shown in the steps above.

On Windows, a file created outside the user profile (for example, under `C:\tools\`) inherits permissions from its parent folder, and is rejected under a folder that grants access to `Users` or others.  
In that case, remove inheritance and grant access only to yourself.

```text
icacls C:\tools\proxy-a.pass /inheritance:r /grant:r "%USERNAME%:F"
```

This removes only inherited permissions.  
Permissions set explicitly on the file (for example `Users:(W)`) remain, so if `icacls C:\tools\proxy-a.pass` shows anyone other than you, remove them with `/remove:g` (for example `icacls C:\tools\proxy-a.pass /remove:g Users`).  
The rejection message names the user or group that is allowed access.

## MCP registration

With `ProxyCommand` in the Host block, the registration command is unchanged: the `ssh` process started by `bridge` reads the Host block.

```bash
claude mcp add backscratcher-a -- /home/alice/.local/bin/backscratcher bridge -- ssh -T target-a /tmp/backscratcher-1000/backscratcher --mcp
```

When applications on the target also need to reach the internet, enable the [HTTP proxy through the client](client-proxy.md).  
If the client itself requires a proxy to reach the internet, set `HTTPS_PROXY` (the internet proxy) in the startup environment of `bridge`.  
Even when it is the same proxy as the SSH route proxy, the `ProxyCommand` setting is not inherited by `bridge`.

When using the `backscratcher-connect` skill, tell the agent that the SSH route goes through a proxy.  
The agent confirms the proxy host, port, user name, and password file location, and presents the Host block.  
The user adds it to `~/.ssh/config` and creates the password file.

## Mapping from Tera Term settings

The items of the Tera Term "Proxy Setup" dialog correspond to the following backscratcher settings.

Table: backscratcher settings equivalent to the Tera Term Proxy Setup dialog

| Tera Term item | backscratcher setting |
| --- | --- |
| Type | Only `HTTP` (`http://` in `-H` may be omitted). `TELNET`, `SOCKS4`, and `SOCKS5` are not supported |
| Hostname | `PROXY` in `-H` |
| Port number | `:PORT` in `-H` (80 when omitted) |
| Username | `USER@` in `-H` |
| Password | The file specified with `--password-file` |
| Connection Timeout in Other setup | `-w` |
| Proxy connection log in Other setup | `-d` (output to standard error; no log file is written) |
| SOCKS and TELNET items in Other setup (name resolution, prompts, messages) | Not applicable |

Write the SSH settings such as the target host name, user name, and key in `HostName`, `User`, and `IdentityFile` of the Host block.

## Troubleshooting

Table: Troubleshooting the SSH route proxy

| Message | Cause | Action |
| --- | --- | --- |
| `rejected the credentials of USER (407)` | Wrong user name or password | Check the password file (newlines, extra spaces) and the user name |
| `requires authentication (407)` | No user name was specified | Add `USER@` to `-H` |
| `offers only SCHEME authentication (407)` | The proxy offers only authentication schemes other than Basic | Use a proxy that supports Basic, or place a local proxy such as cntlm in between |
| `no password for USER@PROXY` | No password could be obtained | Specify `--password-file` |
| `password input was interrupted` | Typing the password on the terminal was interrupted, for example with Ctrl+C (the terminal settings are restored) | Run it again |
| `bad owner or permissions on` (followed by the path of the password file) | The owner or permissions of the file do not meet the conditions (not private to the user, or a symbolic link) | See [Permission check of the password file](#permission-check-of-the-password-file) |
| `refused CONNECT HOST:PORT (403 Forbidden)` | The proxy does not allow the destination or port | Ask the proxy administrator |
| `refused CONNECT HOST:PORT (503 Service Unavailable)` and similar | The proxy cannot reach the destination (including name resolution failures) | Use a `HostName` that the proxy can resolve and reach |
| `cannot connect to SSH route proxy` | The proxy cannot be reached | Check the host and port in `-H` |
| `timed out after 30s waiting for SSH route proxy` | The proxy does not respond | Increase `-w` or check the proxy status |
| `client_loop: send disconnect: Broken pipe` after an idle period | The proxy closed the idle tunnel | Set `ServerAliveInterval 30` (if already set, make it shorter than the proxy's idle timeout) |

Adding `-d` to `ProxyCommand` prints the connection, request transmission, response status, and start of relaying to standard error.

## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Handshake of `backscratcher connect`, order of credential sources, errors, 8-bit transparency, half-close, timeout, password file permissions (Linux, including the check that the file is private to the user) | Verified | Automated tests with a test `CONNECT` proxy, run on Linux (WSL2, amd64) |
| The same automated tests on Windows (except the permission check of the password file) | Verified | Windows 11 Pro for Workstations (build 26300, amd64), go1.27.4 |
| The same automated tests on macOS (except the permission check of the password file) | Verified | CI (GitHub Actions `macos-latest` (`macos-26-arm64`, arm64) and `macos-26-intel` (amd64 macOS)) |
| Permission check of the password file (private to the user) on Windows and macOS | Verified | Automated tests (`internal/routeproxy`). CI (GitHub Actions `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), and `macos-26-intel` (amd64 macOS)) |
| Connection through Squid and error messages (407, 403, 503, unreachable proxy) | Verified | Podman containers: Squid 6.10 (Basic authentication), sshd with OpenSSH 9.9p1 on Oracle Linux 10.2, client with OpenSSH 8.0p1 on Oracle Linux 8.10 (WSL2). Squid is the only route from the client to sshd |
| Scripts of the `backscratcher-connect` skill (`remote.sh`, `detect.sh`, `deploy.sh`, `probe.sh`), nested multi-hop routes and `ProxyJump` | Verified | Same as above |
| MCP operations through `bridge` (`exec_run`, 20 MB `transfer_push` and `transfer_pull`) | Verified | Same as above |
| Combination with the internet proxy (the same Squid as `HTTPS_PROXY` of `bridge`, HTTPS fetched through the target relay proxy) | Verified | Same as above |
| Idle disconnection and `ServerAliveInterval` | Verified | Same as above (Squid `read_timeout` set to 30 seconds) |
| Windows clients: connecting with `ssh`, MCP operations through `bridge` (`exec_run`, 10 MiB `transfer_push` and `transfer_pull`), the 407 message, and not prompting without a terminal | Verified | Windows OpenSSH 9.5p2 and the OpenSSH 10.6p1 of Git for Windows on Windows 11 Pro for Workstations (build 26300, amd64); Squid and sshd are the Linux containers above |
| Typing the password on a terminal with a Windows client (the input is not echoed; after Ctrl+C the input mode is restored and no input is left behind) | Verified | Same as above, typed by hand in Windows Terminal (PowerShell 7.7.0) and conhost (Windows PowerShell 5.1), with Windows OpenSSH and the OpenSSH of Git for Windows |
| Automated test of typing the password on a Windows console (`internal/term`): the typed line is returned on a ConPTY pseudo console, the input is not shown, the input mode is restored, and Ctrl+C interrupts. No prompt when standard error is not a console | Verified | Automated test. Windows 11 Pro for Workstations (10.0.26300.10253, amd64), Go 1.27.5. Also run by `go test` on CI `windows-latest` (Windows Server 2025; skipped where a ConPTY cannot be created) |
| Typing the password on a Linux terminal (echo is restored after Ctrl+C) | Verified | Input sent through a pseudo terminal (the Linux client above) |
| Typing the password on a macOS terminal | Unverified | None |

## Limitations

- Only HTTP `CONNECT` with no authentication or Basic authentication is supported. SOCKS and TELNET proxies, NTLM, Negotiate (Kerberos), and Digest authentication, TLS connections to the proxy (`https://` proxies), and proxy redirects (302) are not supported. For a proxy that requires NTLM or similar authentication, a local proxy that accepts Basic or no authentication (such as cntlm) can be placed in between on the local machine, though this is unverified.
- Proxies between later hops are not supported.
- Terminal password input works only when standard error is a terminal. `SSH_ASKPASS` and OS credential stores are not supported (for the SSH login password itself, see [Storing SSH passwords](ssh-password.md)).
