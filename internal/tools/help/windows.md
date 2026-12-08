# Windows hosts

- The default shell is PowerShell (`powershell`, or as configured in `default_shell` in `sys_get_info`). Pass `"shell": "cmd"` or `"shell": "pwsh"` to `exec_run` or `job_start` to override per call, or start backscratcher with `--windows-shell cmd` to change the server default.
- PowerShell scripts are passed base64-encoded, so quotes, `$`, and newlines in `command` require no extra escaping, and output is UTF-8. Errors go to stderr and `Write-Warning` to stdout, both as plain text; progress output is suppressed. Like `sh -c`, the exit code reflects the last statement (0 on success, the native exit code if a native program failed, or 1 if a cmdlet failed). Prepend `$ErrorActionPreference = 'Stop'` to halt on the first error.
- PowerShell runs in a UTF-8 console without a window, so `stdin` of any Unicode text reaches `$input` intact (topic `encoding`). Its messages, and those of programs it runs, may therefore be in English on non-English systems.
- For `cmd`, `command` is passed verbatim to `cmd /d /s /c` using `cmd.exe` quoting rules.
- If a native program invoked from PowerShell produces garbled output, run it with `shell: "cmd"` so backscratcher decodes using the console code page (`console_charset`).
- Paths accept `\` or `/`; absolute paths require a drive letter (e.g. `C:\work`).
- Prefer `fs_*` tools over `Remove-Item`, `Copy-Item`, and similar cmdlets for cross-platform consistency.
- `exec_sudo` is not available on Windows; privileges depend on the account running backscratcher.
- Stopping a job, `proc_kill`, or hitting a timeout terminates the process (and, for jobs, timeouts, and `proc_kill` with `tree: true`, its descendants) with `TerminateProcess`. Only the `kill` signal is supported, except in `pty` jobs where `interrupt` sends Ctrl-C.
- A non-administrator (Users or Power Users) connected over SSH gets a network logon. Windows then denies the Service Control Manager (`svc_list`, `svc_status`, and `svc_control`, also `sc.exe` and `Get-Service`), Event Log reads (`log_query`, including `System` and `Application`), and CIM/WMI (`Get-CimInstance`, `Get-Net*`, `Get-DnsClient*`, `taskkill`, `tasklist`). Other tools work; use `proc_list`, `proc_kill`, and `net_list_listeners` instead of those commands.
- `pty` uses ConPTY (requires Windows 10 1809 / Windows Server 2019 or later).
- `svc_list`, `svc_status`, and `svc_control` use the Service Control Manager; starting, stopping, pausing, continuing, or reconfiguring services requires an elevated administrator session. `log_query` reads the Event Log (`log`: `System`, `Application`, `Security`, or a channel name; `unit`: provider name); reading `Security` requires administrator privileges.
- `reg_read`, `reg_write`, and `reg_delete` access the Windows registry. Writing to `HKLM\...` requires administrator privileges; `HKCU\...` does not.
- Client proxy (`--permit-proxy`): `curl.exe` (Schannel) fails with `CRYPT_E_REVOCATION_OFFLINE` when certificate revocation servers are unreachable; pass `--ssl-revoke-best-effort`. Windows PowerShell 5.1 `Invoke-WebRequest` ignores `HTTPS_PROXY`; pass `-Proxy` and `-ProxyCredential` built from the variable.

## Build tools (MSVC)

If `cl`, `link`, `nmake` or `msbuild` is not found, the MSVC environment may not be set up in this connection. Do not run `vcvars64.bat` inside each `exec_run`: use `env_init` once, then build with `exec_run` or `job_start` in any shell or with `argv`.

- First check `sys_get_info`'s `session_env`; if the needed environment is already initialized (for example by the administrator's `--init-command` at startup, `source: startup`), do not propose setup again. If its `state` is `failed`, show the reason to the user before proposing a fix. If the tools are still missing, propose the exact setup command to the user, ask which script to run, and wait for agreement. Never guess a script path; use `vswhere` to locate Visual Studio or ask the user.
- Find the installation with `"C:\Program Files (x86)\Microsoft Visual Studio\Installer\vswhere.exe" -latest -products * -property installationPath`; the script is `<path>\VC\Auxiliary\Build\vcvars64.bat` (`vcvarsall.bat x64` or `arm64` for other targets). Ask the user if the machine has its own wrapper script.
- `shell: "cmd"` is required for `.bat` and `.cmd` scripts: `command: "call \"<path>\\vcvars64.bat\""`. A call to another architecture replaces the previous one.
- cmd can misparse a `.bat` or `.cmd` file whose line endings are LF only (labels, `for` blocks, non-ASCII comments). Such a script may print errors and still exit 0, so `env_init` reports `applied: true` without the expected variables. If `added` lacks variables such as `INCLUDE` or `LIB`, check the script's line endings and ask the user to convert it to CRLF.
- From PowerShell, `Import-Module "<path>\Common7\Tools\Microsoft.VisualStudio.DevShell.dll"; Enter-VsDevShell -VsInstallPath "<path>" -SkipAutomaticLocation -DevCmdArguments "-arch=x64"` also works (`-SkipAutomaticLocation` keeps the working directory).
- The first run can take several seconds; set `timeout_sec` generously (for example 120).
- Pass the project directory as `cwd` of `exec_run`: the working directory set by the script is not kept.

## Remote DNS on Windows

Windows has no per-process resolver hook. With `--remote-dns --remote-dns-listen 127.0.0.1:53` on the target (and `--remote-dns` on the bridge), backscratcher serves A/AAAA queries on that loopback address through the bridge; `sys_get_info` reports it as `remote_dns_listen`. Programs that query DNS servers themselves (for example Node.js `dns.resolve4`) use it when the network adapter has no DNS server. For the OS resolver (`getaddrinfo`, .NET, curl, ping), queries must be routed to it. The change is machine-wide: ask the user and obtain explicit approval before making it, either way below; never make it on your own judgment.

To see whether lookups reach the bridge and why one failed, call `dns_status` on the bridge (published when `bridge` has `--remote-dns`): each event gives the name, the family, a `result` (`resolved`, `not_found`, `failed`, `denied`) and a fixed `reason`.

`--remote-dns-configure` (with `--remote-dns-listen 127.0.0.1:53`, in an elevated administrator session) adds the settings at startup and removes them on exit: an NRPT rule commented `backscratcher-remote-dns pid=<pid>` in a volatile registry key under `HKLM\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig` and, only when there is no IPv4 default route, a loopback default route (metric 9999, active store). Nothing is written to disk and a restart clears both. If backscratcher is killed they remain until the next start with the option removes leftovers of sessions that no longer run, or a restart. `sys_get_info` lists the changes as `remote_dns_configured`. While the added route exists, direct outbound connections time out (about 21 seconds) instead of failing at once.

Without that option, an administrator can apply the same volatile rule by hand (with the same approval) with the manual procedure in the remote DNS document. Do not use `Add-DnsClientNrptRule`: it writes a persistent rule.

`getaddrinfo` returns IPv4 answers only when an IPv4 default route exists; on a network without a default gateway it reports "no data of the requested type". A target with a default gateway needs only the NRPT rule. Otherwise any next hop works, including the loopback interface (`New-NetRoute -DestinationPrefix 0.0.0.0/0 -InterfaceIndex (Get-NetIPAddress -IPAddress 127.0.0.1).InterfaceIndex -NextHop 0.0.0.0 -RouteMetric 9999 -PolicyStore ActiveStore`). `Resolve-DnsName` works without one. While the rule remains and no session serves the address, lookups fail immediately.
