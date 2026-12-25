# Client-side name resolution (remote-dns)

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/remote-dns.md](../ja/remote-dns.md)) is the single source of truth (SSOT) and takes precedence if they differ.

Relay Linux/glibc target processes' `getaddrinfo` calls over the existing MCP connection to the connecting machine. This optional feature needs no root access or changes to `/etc/resolv.conf`, `/etc/hosts`, or service configuration. It is disabled by default.

On a Linux target that cannot prepare the adapter (no C compiler, musl, and so on), startup continues without it, and the DNS server and a rewrite of `/etc/resolv.conf` can relay lookups instead ([Linux targets where the adapter does not work](#linux-targets-where-the-adapter-does-not-work)). On Windows targets, resolution goes through a DNS server on the target's loopback address instead; this requires changes to the OS resolver configuration (administrator rights) ([Windows targets](#windows-targets)).

```mermaid
flowchart LR
    Process["Target: exec_run / job_start<br/>code-server and inheriting children"] --> Hook["LD_PRELOAD<br/>getaddrinfo"]
    Hook --> Socket["Per-session Unix socket<br/>owner-only access"]
    Socket --> Channel["Existing MCP / SSH connection<br/>dedicated DNS channel"]
    Channel --> Resolver["Client: Go standard resolver"]
    Resolver --> DNS["Client DNS / hosts"]
```

Figure: Name resolution relay path on a Linux target

## Use cases

Table: Use cases

| Use case | Features |
|---|---|
| The target has no DNS and a program resolves names itself before connecting (for example, Copilot CLI's built-in Web Fetch fails with `failed to lookup address information`) | remote-dns |
| Web access from a target with neither DNS nor outbound connectivity | remote-dns and the [client HTTP proxy](client-proxy.md) |
| Client-side resolution also in code-server extension and agent hosts (such as the in-editor Copilot Chat) | The above plus the [code-server patched-copy mode](#extension-and-agent-hosts-in-code-server) |

Proxy-aware programs (such as curl) pass the destination hostname to the proxy, which resolves it on the client side. remote-dns is not needed for proxy traffic alone.

## Enable

Pass `--remote-dns` on both the client (`bridge`) and the target. The target needs the name resolution adapter (a shared library).

Table: Adapter sources

| Adapter source | Target options | Requirement |
|---|---|---|
| Placed by the backscratcher-connect skill's `deploy.sh` (recommended) | `--remote-dns --remote-dns-library <printed path>` | The adapter exists in the skill's `bin/` (included in release archives) |
| `dist/libbackscratcher_dns-linux-<arch>.so` from a release archive, transferred manually | `--remote-dns --remote-dns-library <absolute path>` | Matches the target CPU |
| Built on the target | `--remote-dns` only | `cc` and glibc development headers on the target |

### With the skill

When `deploy.sh` places the binary on a glibc Linux target, it also places the matching adapter beside it as `libbackscratcher_dns.so`. It checks that the target can actually `LD_PRELOAD` it and prints `dns adapter deployed: <absolute path>`. The skill presents a registration command with that path as `--remote-dns-library`. Users do not need to prepare the adapter.

```bash
backscratcher bridge --remote-dns -- \
  ssh -T target /tmp/backscratcher-1000/backscratcher --mcp --remote-dns \
    --remote-dns-library /tmp/backscratcher-1000/libbackscratcher_dns.so
```

### Manual preparation

Release archives include `libbackscratcher_dns-linux-amd64.so` and `libbackscratcher_dns-linux-arm64.so` in `dist/` and in the backscratcher-connect skill's `bin/`. CI builds them on AlmaLinux 8 (glibc 2.28) and checks that they require only glibc 2.17 symbols or older. Transfer the one matching the target CPU and pass its absolute path to `--remote-dns-library`.

To build from source, run `make dns-lib` on a system with the same CPU architecture and a glibc version no newer than the target's. Without `--remote-dns-library`, the target compiles the adapter from the embedded C source with `cc` at session startup.

The adapter carries a version marker (the symbol `backscratcher_dns_adapter_v3`). If the library passed with `--remote-dns-library` lacks this marker (for example, one built from the source of another version), the target does not load it and continues without the adapter. With `--remote-dns-require`, it stops with an error at startup. Use the adapter from the same release archive as the `backscratcher` binary.

### Behavior when enabled

- `exec_run` and `job_start` receive `LD_PRELOAD`, `BACKSCRATCHER_DNS_LIBRARY`, and `BACKSCRATCHER_DNS_SOCKET` (and `BACKSCRATCHER_DNS_FALLBACK=1` with `--remote-dns-fallback`) after the session environment and automatic client proxy settings. These variables replace values set by the user, while preserving existing preload libraries. Policy `--unset-env` filtering and explicit call `env` overrides apply afterward.
- Inspect `remote_dns`, `remote_dns_library`, `remote_dns_socket`, and `remote_dns_fallback` (output as `true` only with `--remote-dns-fallback`) in `sys_get_info`. When the adapter could not be prepared, `remote_dns_adapter_error` (the reason) and, when nothing relays lookups, `remote_dns_inactive` (`true`) are added.
- The adapter and owner-only socket live in a private per-session temporary directory removed on disconnect. The original passed with `--remote-dns-library` is retained.
- While the adapter is in use, `exec_run` and `job_start` also receive `GODEBUG=netdns=cgo`, so that name resolution of Go programs built with cgo goes through `getaddrinfo`, which the adapter relays. An existing `GODEBUG` (session environment, call `env`, or process environment) gets `,netdns=cgo` appended; if `GODEBUG` already names `netdns`, the user's value is kept unchanged. It has no effect on Go programs built with `CGO_ENABLED=0` ([Results by resolution path on Linux](#results-by-resolution-path-on-linux)).
- A target started with `--remote-dns` without a bridge stops with `bridge must enable --remote-dns`.
- For behavior when the adapter cannot be prepared, see [Linux targets where the adapter does not work](#linux-targets-where-the-adapter-does-not-work).

### Allowing and refusing names to resolve

`--remote-dns-allow-host` and `--remote-dns-deny-host` on `bridge` restrict the names resolved on the connecting machine and returned to the target. Both require `--remote-dns` and accept a host-name glob or a CIDR with an optional port (`HOST[:PORT]`, `CIDR[:PORT]`), comma-separated or repeatable. Because the destination is a name lookup, a `unix:` rule is refused at startup.

When both lists are empty (the default), every name and address is returned, including loopback, private addresses, static addresses on a closed network, and their names.

When rules are given, each name is handled as in the following table. Deny wins over allow.

Table: State of the rules and the addresses returned

| State of the rules | Addresses returned |
|---|---|
| The name matches a deny host-name rule | Refused before resolution |
| There are no allow rules, or the name matches an allow host-name rule | Those left after removing addresses in deny CIDRs |
| The name matches no allow host-name rule, and the allow rules contain a CIDR | Those in an allow CIDR and outside every deny CIDR |
| The name matches no allow host-name rule, and the allow rules contain no CIDR | Refused before resolution |

When resolution gave at least one address and all of them were removed, the lookup is refused.

- Host names are compared without regard to case or a trailing `.`.
- A rule with no port matches every lookup; a rule with a port matches only when that port glob matches `53` (`:53` matches lookups; `:80` does not).
- An IPv4-mapped IPv6 address (such as `::ffff:10.0.0.1`) is unmapped before comparison.
- Refused lookups are answered to the adapter and `--remote-dns-listen` with `ERR NONAME`.
- The Linux adapter returns `ERR NONAME` as `EAI_NONAME`. With `--remote-dns-fallback`, the adapter cannot distinguish a refusal from an unknown name, so it also re-resolves refused names via the target's `getaddrinfo`.
- The DNS server of `--remote-dns-listen` does not fall back. `ERR NONAME` for one address family is NODATA. When no family has an address (an `any` lookup is also `ERR NONAME`), the answer is NXDOMAIN.
- For how refused lookups are recorded, see [dns_status (bridge)](#dns_status-bridge).
- Numeric IPs, `localhost`, and `AI_NUMERICHOST` stay with the target's libc, so these rules do not apply to them.
- Giving either option without `--remote-dns` stops startup with `--remote-dns-allow-host and --remote-dns-deny-host require --remote-dns`.

### Fallback to the target's resolver

To also resolve names that exist only in the target's `/etc/hosts` or internal DNS, add `--remote-dns-fallback` (takes no value) on the target.

```bash
backscratcher bridge --remote-dns -- \
  ssh -T target /tmp/backscratcher-1000/backscratcher --mcp --remote-dns --remote-dns-fallback \
    --remote-dns-library /tmp/backscratcher-1000/libbackscratcher_dns.so
```

- Only when the connecting machine answers `ERR NONAME`, the adapter calls the target's own `getaddrinfo` with the original arguments and returns its result. Because a host-rule refusal is also `ERR NONAME`, fallback resolves refused names on the target too.
- Timeouts on the connecting machine and relay failures do not fall back; they fail with `EAI_AGAIN`.
- Names resolved by the connecting machine use its answer even if the target's `/etc/hosts` has another address.
- Passing this option without `--remote-dns`, or on a target other than Linux (such as Windows), stops startup with an error.
- `dns_status` and the target's `remote_dns_lookup` audit events record the result of the relayed lookup, not of the fallback ([dns_status (bridge)](#dns_status-bridge)).

## Linux targets where the adapter does not work

A Linux target that cannot prepare the adapter (no `cc` or glibc headers, a musl system, or a `--remote-dns-library` that fails the check) continues without it instead of stopping at startup. The reason is recorded once on standard error and in the target operation log (`remote_dns_adapter_unavailable`), and shown in `sys_get_info` as `remote_dns_adapter_error` and in `bridge`'s `dns_status` as `notice`.

- When `--remote-dns-listen` is not given either, nothing is relayed. Standard error, `dns_status` `notice`, and `sys_get_info` `remote_dns_inactive` (`true`) report that remote-dns is inactive, and no remote-dns environment variables (`LD_PRELOAD`, `BACKSCRATCHER_DNS_*`, `GODEBUG`) are set for `exec_run` / `job_start`.
- When `--remote-dns-listen` is given, only the DNS server relays lookups.
- The option `--remote-dns-require` (no value, requires `--remote-dns`) stops startup with an error when the adapter cannot be prepared. Use it where the adapter is mandatory (without using the DNS server or `/etc/resolv.conf`).
- Even when the adapter cannot be prepared, the connection fails with `target requires remote DNS; start the bridge with --remote-dns` if `bridge` does not have `--remote-dns`.
- No adapter for musl is built.

### DNS server (--remote-dns-listen)

`--remote-dns-listen` also works on Linux targets, with or without the adapter. It listens on loopback addresses only and relays A and AAAA queries to the client (the same implementation as on Windows; for answers see "Answers" under [Windows targets](#windows-targets)).

It runs independently of the adapter and can listen on a port other than 53 (for example `127.0.0.1:5353`) as an ordinary user. Because the OS resolver does not use it in that case, point each program at it ([Workarounds without root](#workarounds-without-root)).

### Rewriting /etc/resolv.conf (--remote-dns-configure)

```bash
backscratcher bridge --remote-dns -- \
  ssh -T target sudo /tmp/backscratcher-0/backscratcher --mcp --remote-dns \
    --remote-dns-listen 127.0.0.1:53 --remote-dns-configure
```

On a Linux target, `--remote-dns-configure` requires that the effective user is root and that `--remote-dns-listen` is a loopback address with port 53; otherwise startup stops with an error. Containers usually run as root, so it works there as is.

- **What is written**: `/etc/resolv.conf` becomes `nameserver <listen address>` plus the original `search`, `domain`, and `options` lines. Original `nameserver` lines are not kept.
- **Why it is rewritten, not replaced**: Because `/etc/resolv.conf` in containers is a bind mount that cannot be replaced by rename, the content of the same file is rewritten. When `/etc/resolv.conf` is a symbolic link, the target file is rewritten.
- **Saving the original**: Before rewriting, the original content, process ID, and SHA-256 digest of the written content are saved in `/run/backscratcher/resolv-<process ID>.json` (or `backscratcher-remote-dns/` in the temporary directory when `/run/backscratcher` cannot be created), using only a private directory owned by the user and not writable by others.
- **Restoring**: On disconnect, the original content is restored only if the file digest still matches what backscratcher wrote. If something else (DHCP client, `resolvconf`, and so on) changed it, the file is left as is and the event is recorded on standard error and in the operation log (`remote_dns_note`).
- **Changes left by a forced exit**: Changes whose process ID in the saved file belongs to a process that has ended are restored at the next start with `--remote-dns-configure` and by `backscratcher remote-dns cleanup` (run as root). Because Linux has no watcher process, a forced exit leaves the file rewritten until the next start or `remote-dns cleanup`, and lookups fail meanwhile since nothing answers `nameserver 127.0.0.1`.
- **Changes of another running `backscratcher`**: Left in place. `backscratcher remote-dns cleanup` reports them as `state file <saved file> is in use by backscratcher (pid N); left in place`.
- **Checking**: Applied changes are listed in `remote_dns_configured` of `sys_get_info`.

> [!IMPORTANT]
> While the file is rewritten, name resolution of the whole target (every user and service) goes through the client. Before passing `--remote-dns-configure`, tell the user the following and obtain their approval.
>
> - `/etc/resolv.conf` is rewritten
> - If the target `backscratcher` is killed, the rewrite remains until the next start or `remote-dns cleanup`
> - The names target programs look up are sent to the client network
>
> Agents must not add this option without approval.

### Results by resolution path on Linux

Table: Relay by resolution path on Linux

| Path | Adapter (`LD_PRELOAD`) | `GODEBUG=netdns=cgo` | DNS server and `/etc/resolv.conf` (root) |
|---|---|---|---|
| Dynamically linked glibc programs (`getaddrinfo`) | Relayed | Not applicable | Relayed |
| Go programs built with cgo | Relayed (through `getaddrinfo`) | Required (added automatically for `exec_run` / `job_start`) | Relayed |
| Go programs built with `CGO_ENABLED=0` | Not relayed (own resolver) | No effect | Relayed (reads `/etc/resolv.conf` itself) |
| musl programs (Alpine and others) | Cannot be used (the adapter is for glibc) | Not applicable | Relayed |
| Statically linked programs | Not relayed (`LD_PRELOAD` has no effect) | Not applicable | Relayed if the implementation reads `/etc/resolv.conf` |
| Node.js `dns.lookup` | Relayed on glibc | Not applicable | Relayed |
| Node.js `dns.resolve*` | Not relayed (queries a DNS server directly) | Not applicable | Relayed (uses the `nameserver` of `/etc/resolv.conf`) |
| setuid programs | Not relayed (`LD_PRELOAD` is ignored) | Not applicable | Relayed if the implementation reads `/etc/resolv.conf` |

A path through `getaddrinfo` is also relayed with `/etc/resolv.conf` pointing at the DNS server, but names in `/etc/hosts` and caches (`nscd`, `systemd-resolved`) can be consulted before `/etc/resolv.conf`.

### Workarounds without root

When `--remote-dns-configure` cannot be used (not root, port 53 unavailable), run only the DNS server with `--remote-dns-listen 127.0.0.1:<port>` and point each program at it.

- Node.js: `dns.resolve*` and `dns.Resolver` after `require("dns").setServers(["127.0.0.1:5353"])`.
- `dig` and `nslookup`: `dig @127.0.0.1 -p 5353 <name>` and `nslookup -port=5353 <name> 127.0.0.1`.
- Go: connect to `127.0.0.1:5353` from `net.Resolver{PreferGo: true, Dial: ...}`.

## Windows targets

Windows has no counterpart to `LD_PRELOAD` that replaces name resolution per process. Instead, the target `backscratcher` runs a DNS server on a loopback address and relays A and AAAA queries over the existing MCP connection to the connecting machine. To point the OS resolver (the DNS Client service) at this server, an administrator adds a rule to the NRPT (Name Resolution Policy Table, the Windows mechanism that selects DNS servers per namespace).

```mermaid
flowchart LR
    Process["Target process<br/>getaddrinfo / .NET / curl"] --> Client["Windows DNS Client<br/>NRPT rule '.' → 127.0.0.1"]
    Client --> Stub["backscratcher DNS server<br/>127.0.0.1:53 (UDP / TCP)"]
    Stub --> Channel["Existing MCP / SSH connection<br/>DNS channel"]
    Channel --> Resolver["Client: Go standard resolver"]
```

Figure: Name resolution relay path on a Windows target

### Procedure (automatic configuration)

Pass `--remote-dns` on both ends; on the target, pass the listen address with `--remote-dns-listen` and automate the OS settings with `--remote-dns-configure`. On a Windows target, omitting `--remote-dns-listen` stops startup with an error.

```bash
backscratcher bridge --remote-dns -- \
  ssh -T target C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe \
    --mcp --remote-dns --remote-dns-listen 127.0.0.1:53 --remote-dns-configure
```

`--remote-dns-configure` adds the following settings to the OS at startup and removes them on exit. Both settings are volatile and nothing is written to disk, leaving the persistent registry and route store unchanged (the NRPT rule is placed in a volatile registry key cleared on restart, and the route is placed in the ActiveStore).

Table: Settings applied by `--remote-dns-configure`

| Setting | Content | On exit |
|---|---|---|
| NRPT rule | Sends queries for the namespace `.` (every name) to the listen address. Created as a volatile key under `DnsPolicyConfig`, commented `backscratcher-remote-dns pid=<process ID>`. If the `DnsPolicyConfig` key itself is missing, it is created as a volatile key too | Removed (a `DnsPolicyConfig` key it created is removed when empty) |
| Loopback default route | Only when there is no IPv4 default route: a route with the loopback interface as next hop (metric 9999) in the ActiveStore. Not added when a default route (a default gateway) exists | Removed if it was added |

How long the settings remain depends on how the session ends.

Table: How a session ends and what happens to the settings

| How it ends | What happens to the settings |
|---|---|
| Normal exit, client disconnect (including a killed client-side bridge or ssh) | Removed on exit |
| Target `backscratcher` killed | The watcher process (below) cleans up right after exit. If the watcher could not be started, `backscratcher remote-dns cleanup`, the next start with `--remote-dns-configure`, or a restart cleans up; until then they remain, and lookups fail immediately since nothing answers the leftover rule |
| Restart, power loss | All gone, because they are volatile |

At startup, cleanup covers rules whose comment is `backscratcher-remote-dns` alone (added by the manual procedure), rules whose comment carries the process ID of a `backscratcher` that has ended, an empty volatile `DnsPolicyConfig` key, and loopback default routes with metric 9999. If another running session owns a rule, startup stops with an error. `sys_get_info` reports applied settings as `remote_dns_configured`.

> [!IMPORTANT]
> Even though they are volatile, the settings affect name resolution for the whole machine while they exist, including every user and service on the target. Before passing `--remote-dns-configure`, tell the user the following and obtain their approval. The same applies to the manual procedure.
>
> - An NRPT rule is added, and a loopback default route when needed
> - Where the watcher process cannot be started, a killed `backscratcher` leaves the settings until `backscratcher remote-dns cleanup`, the next start, or a restart
>
> Agents must not add this option or run the manual commands without that approval.

To use `--remote-dns-configure`, the connecting user must be an administrator in an elevated session. Windows OpenSSH grants administrators an elevated token with public key authentication. Without elevation, startup stops with an error.

Because a persistent key cannot be created under a volatile key, an administrator cannot add persistent rules with `Add-DnsClientNrptRule` while backscratcher keeps a volatile `DnsPolicyConfig` key it created.

#### Recovery from a forced exit

- **Watcher process**: After adding the settings, `backscratcher` starts its own executable as a watcher process. The watcher waits for `backscratcher` to exit and removes that session's NRPT rule if it still exists, and an empty volatile `DnsPolicyConfig` key if there is one. If the session added the loopback default route, it also removes the route unless another running `backscratcher` owns a rule. When it removed any of these, it flushes the resolver cache. If a normal exit already removed the settings, it does nothing. The watcher does not inherit the SSH session's standard input and output, and records nothing in the audit log.
- **When the watcher cannot be started**: `backscratcher` runs in a Job Object so its child processes end with it, and starts the watcher outside it. When an outer Job Object (such as one sshd creates) does not permit that, `backscratcher` continues without a watcher and writes `remote DNS: the cleanup watcher could not leave the job object (<reason>); if backscratcher is killed, run "backscratcher remote-dns cleanup" as an administrator or restart Windows` to standard error. The settings are still applied.
- **Manual cleanup**: Run the following in an elevated administrator PowerShell. It removes rules of `backscratcher` processes that no longer run, an empty volatile `DnsPolicyConfig` key, and (when no running `backscratcher` owns a rule) the loopback default route with metric 9999, printing one line per change. Rules of a running `backscratcher` are left in place with `rule <subkey> is in use by backscratcher (pid N); left in place`; when nothing needs cleanup, it prints `nothing to clean up`. Without elevation, it exits with status 1.

```powershell
backscratcher.exe remote-dns cleanup
```

### Procedure (manual configuration)

Without `--remote-dns-configure`, an administrator applies the settings after obtaining the user's approval. `Add-DnsClientNrptRule` creates persistent rules, so this procedure creates the volatile key directly.

1. Start with the same command as the automatic procedure, without `--remote-dns-configure`.
2. From an elevated PowerShell, add a volatile NRPT rule, and a loopback default route in the ActiveStore when there is no IPv4 default route (`exec_run` can run it as well).

   ```powershell
   $base = 'SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig'
   $rw = [Microsoft.Win32.RegistryKeyPermissionCheck]::ReadWriteSubTree
   $vol = [Microsoft.Win32.RegistryOptions]::Volatile
   $hklm = [Microsoft.Win32.Registry]::LocalMachine
   $p = $hklm.OpenSubKey($base, $true)
   if (-not $p) { $p = $hklm.CreateSubKey($base, $rw, $vol); $p.SetValue('backscratcher-remote-dns', 'volatile parent') }
   $k = $p.CreateSubKey('{5f0c8b8e-6d1a-4c2e-9b7a-686f73747368}', $rw, $vol)
   $k.SetValue('Version', 2, 'DWord'); $k.SetValue('ConfigOptions', 8, 'DWord')
   $k.SetValue('GenericDNSServers', '127.0.0.1'); $k.SetValue('IPSECCARestriction', ''); $k.SetValue('DisplayName', '')
   $k.SetValue('Name', [string[]]@('.'), 'MultiString'); $k.SetValue('Comment', 'backscratcher-remote-dns')
   $k.Close(); $p.Close()
   $lo = (Get-NetIPAddress -AddressFamily IPv4 -IPAddress 127.0.0.1).InterfaceIndex
   if (-not (Get-NetRoute -AddressFamily IPv4 -DestinationPrefix 0.0.0.0/0 -ErrorAction SilentlyContinue)) {
     New-NetRoute -DestinationPrefix 0.0.0.0/0 -InterfaceIndex $lo -NextHop 0.0.0.0 -RouteMetric 9999 -PolicyStore ActiveStore | Out-Null
   }
   Clear-DnsClientCache
   ```

3. Remove the rule and the added route when finished.

   ```powershell
   $base = 'SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig'
   $hklm = [Microsoft.Win32.Registry]::LocalMachine
   $p = $hklm.OpenSubKey($base, $true)
   if ($p) {
     $p.DeleteSubKey('{5f0c8b8e-6d1a-4c2e-9b7a-686f73747368}', $false)
     $made = $p.GetValue('backscratcher-remote-dns') -eq 'volatile parent'
     $empty = $p.SubKeyCount -eq 0
     $p.Close()
     if ($made -and $empty) { $hklm.DeleteSubKey($base) }
   }
   $lo = (Get-NetIPAddress -AddressFamily IPv4 -IPAddress 127.0.0.1).InterfaceIndex
   Get-NetRoute -AddressFamily IPv4 -DestinationPrefix 0.0.0.0/0 -InterfaceIndex $lo -ErrorAction SilentlyContinue |
     Where-Object RouteMetric -eq 9999 | Remove-NetRoute -Confirm:$false
   Clear-DnsClientCache
   ```

Without `--remote-dns-configure`, `backscratcher` does not change OS settings.

### Results by resolution path

Table: Resolution paths on Windows

| Resolution path | DNS server only | With the NRPT rule |
|---|---|---|
| OS resolver (`getaddrinfo`: .NET `Dns`, Node.js `dns.lookup`, `curl.exe`, `ping`, Go `net`) | Fails | Succeeds, but needs an IPv4 default route (below) |
| `Resolve-DnsName` | Fails | Succeeds (no default route needed) |
| Programs querying DNS servers themselves (Node.js `dns.resolve4`) | Succeeds when no DNS server is set on the network adapter (127.0.0.1 is their default) | Succeeds |

- **Default route**: Without an IPv4 default route, Windows `getaddrinfo` returns `The requested name is valid, but no data of the requested type was found` (WSANO_DATA) even after receiving an answer. A target with a default gateway needs no added route; the NRPT rule alone is enough. Without a gateway, any next hop works: the loopback interface, the local network (on-link), or a host that does not forward packets.
- **While the added route exists**: Direct outbound connections time out after about 21 seconds instead of failing immediately with "network unreachable". None of these routes reaches outside, whatever the next hop.
- **Answers**: A and AAAA are answered, with a CNAME when the canonical name differs from the query name (TTL is 30 seconds). Other types (HTTPS, SVCB, PTR, MX, and so on) get an empty answer (NODATA). NXDOMAIN is returned only for names without addresses in any family, so the OS does not cache an IPv6-only name as missing.
- **Listening**: Only loopback addresses are accepted. If another session uses the same address, startup stops with a bind error. The server listens only while connected, closes on disconnect, and is reported in `sys_get_info` as `remote_dns_listen`.
- **Access control**: Unlike the private Linux socket, every user and service on the target can query it. The NRPT rule also applies to the whole machine.
- **Lookups by OS services**: While the NRPT rule exists, name lookups by OS services such as Windows Defender, Windows Update, and telemetry are relayed to the client too (for example `wdcp.microsoft.com`, `ctldl.windowsupdate.com`, and `self.events.data.microsoft.com`). Only name resolution is relayed and connections follow the target's network; when asking for approval, tell the user that the client network will see queries from the target OS.
- **`nslookup`**: Does not use the NRPT rule and queries the network adapter's DNS server directly (without one, it queries `fec0:0:0:ffff::1` and fails). To check, specify the server (`nslookup <name> 127.0.0.1`) or use `Resolve-DnsName`.
- **Names without a dot**: Single-label names without a dot are not relayed through OS name resolution (`ping`, etc.) or plain `Resolve-DnsName`, even with the NRPT rule, because by default the Windows DNS client does not send them to DNS. A single-label name known only to the client resolves with `Resolve-DnsName -DnsOnly <name>` or `Resolve-DnsName <name>.` (with a trailing dot). `ping` does not resolve it even with a trailing dot. Names with a dot are relayed through OS name resolution too.
- **A rule left after disconnect**: With nothing answering, lookups fail immediately without waiting. Remove it with step 3 of the manual procedure, start again with `--remote-dns-configure`, or restart.
- **Environment variables**: `exec_run` and `job_start` environments are unchanged. Because the relay is configured OS-wide, descendants such as code-server's extension host use the same path.

## Combine with the HTTP proxy

Name resolution does not create a network route. For web access from targets without outbound connectivity, also enable the [client HTTP proxy](client-proxy.md):

```bash
backscratcher bridge --remote-dns --proxy \
  --proxy-allow-host api.github.com:443 -- \
  ssh -T target /path/to/backscratcher --mcp --remote-dns --permit-proxy
```

To use code-server, start it with `job_start` in this session. Existing processes keep their environment. No Python service, second MCP session, or remote port forward is required.

DNS queries are not filtered by HTTP proxy allow or deny rules; name scope is filtered separately with `--remote-dns-allow-host` and `--remote-dns-deny-host` (when both are empty, arbitrary client-side resolution is permitted). HTTP/HTTPS destinations remain restricted by proxy rules, so resolving a name does not bypass a `403` denial.

## Extension and agent hosts in code-server

VS Code removes `LD_PRELOAD` when starting extension and agent hosts. Setting the adapter on the code-server parent therefore does not reach the in-editor Copilot Chat or the bundled Copilot SDK (`copilot-runtime`). The Linux code-server skill's `start.sh` offers an explicitly selected patched-copy mode (normal startup uses the original distribution).

### Procedure

1. Start `backscratcher` at both ends with `--remote-dns`. For web access, also enable the client HTTP proxy and the required destination rules.
2. Install code-server on the target (if code-server is already installed with an older `<kit>/scripts/linux`, transfer the skill's `scripts/linux` to update it; the installed code-server distribution can be reused as is).
3. Start `start.sh` with `job_start` and set `BACKSCRATCHER_CODE_SERVER_REMOTE_DNS: "1"` in `env`. `<kit>` is the absolute path of the deployed kit.

   ```json
   {
     "argv": ["bash", "<kit>/scripts/linux/start.sh"],
     "env": {
       "BACKSCRATCHER_CODE_SERVER_REMOTE_DNS": "1",
       "CODE_SERVER_WORKSPACE": "/absolute/path/to/workspace"
     }
   }
   ```

`start.sh` uses normal user data. To check alongside an existing instance, run the patched copy's `bin/code-server` directly with a separate port, `--user-data-dir`, and `--session-socket`, and pass the same activation variable (do not share a running user-data directory).

Stop with `job_stop` for the job and `forward_close` for the forward. To return to the normal distribution, omit `BACKSCRATCHER_CODE_SERVER_REMOTE_DNS` or set it to `0` on the next `start.sh` launch (existing processes keep their environment). The patched copy persists after the session and is removed by normal code-server uninstallation.

### How the patched copy works

The first launch creates an independent `code-server-4.144.0-remote-dns-v1` copy beside the original. Reserve about 800 MiB (an approximation rounded up to 100 MiB). Free space is checked before patching, and the copy is moved into its final directory name only after JavaScript syntax checks pass. The original distribution and running sessions are not modified. Restarts verify the manifest and patched hashes rather than recreating the copy, and any modification is rejected rather than repaired.

Supported inputs are official code-server 4.144.0 / VS Code 1.144.0 Linux amd64 and arm64 distributions. Patching requires matching the SHA-256 hashes of the three target files and the four target strings to be patched. Unknown versions, modified files, and duplicate patches are rejected.

```mermaid
flowchart LR
    Env["Create child environment"] --> Sanitize["Existing VS Code sanitization"]
    Sanitize --> Restore["Explicit mode only<br/>restore session DNS adapter"]
    Restore --> Fork["Start extension host / IPC child"]
    Fork --> Load["Dynamic loader maps the adapter"]
```

Figure: Flow of restoring the DNS adapter in the patched copy

The patch is inserted immediately before child launches in `lib/vscode/out/server-main.js`, `lib/vscode/out/vs/workbench/api/node/extensionHostProcess.js`, and `lib/vscode/out/vs/platform/agentHost/node/agentHostMain.js` of the patched copy. It retains removal of `NODE_OPTIONS` and other variables and never restores the original `LD_PRELOAD` wholesale. It uses inherited `BACKSCRATCHER_DNS_LIBRARY` and `BACKSCRATCHER_DNS_SOCKET` and sets only the same session's adapter. Values from another session, unsafe ownership or permissions, symbolic links, and stale sockets after disconnect are rejected.

Browser Web extensions, custom DNS APIs, and extension-specific launch paths that remove the variable themselves are not covered.

## Diagnostics

Check name resolution, environment inheritance, and HTTP proxy destination rules separately.

### dns_status (bridge)

This tool is published only when `bridge` has `--remote-dns`. It returns the results of the lookups that arrived from the target, up to the latest 100.

- **Inputs**: Like `forward_status`, `after_seq` and `max_events` (1–100, default `20`; `0` is the same as omitting it).
- **Outputs**: `next_seq`, `truncated`, and the fields in the following table.

Table: dns_status output

| Field | Content |
| --- | --- |
| `state` | `ready` or `disconnected` |
| `notice` | Why the target runs without the adapter, or that remote-dns is not active; omitted otherwise |
| `allow_hosts` | `--remote-dns-allow-host` rules; omitted when every name is allowed |
| `deny_hosts` | `--remote-dns-deny-host` rules; omitted when unset |
| `active_connections` | Open channel streams, including HTTP proxy and port forwarding |
| `events` | Lookup events (below) |

Each lookup produces one event with `seq`, `time`, `name`, `family` (`any`, `ipv4`, `ipv6`; omitted when a malformed request gave none), `result`, `reason`, `addresses` (count of resolved addresses, only for `resolved`), and `duration_ms`. The resolved addresses themselves are not recorded. When an A or AAAA query gets `ERR NONAME`, the DNS server of `--remote-dns-listen` makes an additional `any` lookup, so one DNS query produces two events.

Table: dns_status result and reason

| `result` | `reason` | Meaning |
| --- | --- | --- |
| `resolved` | `resolved` | The name was resolved |
| `not_found` | `name not found` | The name does not exist |
| `failed` | `lookup timeout` | The 3-second limit passed |
| `failed` | `lookup failed` | Any other failure |
| `denied` | `connection limit reached` | `bridge` refused the lookup at the channel stream limit (64) |
| `denied` | `denied by host rules` | Refused by `--remote-dns-allow-host` or `--remote-dns-deny-host`. No addresses are recorded. The reply to the caller is `ERR NONAME` |
| `denied` | `invalid request` | A malformed lookup |

- `dns_status` records results handled on the `bridge` side. A name resolved by the target's `--remote-dns-fallback` also appears as `not_found` when the connecting machine does not know it.
- The target's audit log records every lookup the target tried to relay as `remote_dns_lookup`, including those that never reached `bridge` because of the channel stream limit. The fields are `name`, `family`, `result`, and `reason`.
- Because the target sees only the relayed reply, `result` and `reason` of the two records can differ for the same lookup, as in the following table.

Table: How dns_status and remote_dns_lookup record the same event

| Event | Recorded in `dns_status` | Recorded in `remote_dns_lookup` |
| --- | --- | --- |
| The connecting machine does not know the name (the reply is `ERR NONAME`) | `not_found`, `name not found` | `not_found`, `name not found` |
| Refusal by host rules (the reply is `ERR NONAME`) | `denied`, `denied by host rules` | `not_found`, `name not found` |
| Timeout | `failed`, `lookup timeout` | `failed`, `lookup failed` |
| Relay failure in which the lookup does not reach `bridge` | Not recorded | `failed`, `lookup failed` |
| Refusal by `bridge` at the channel stream limit | `denied`, `connection limit reached` | `denied`, `connection limit reached` |
| Refusal by the target at the channel stream limit | Not recorded | `denied`, `connection limit reached` |

Table: Diagnostic checks

| Symptom or check | Interpretation |
|---|---|
| `getaddrinfo` errors (`failed to lookup address information`, `ENOTFOUND`, `EAI_AGAIN`) | Name resolution failed. Check with `dns_status` whether the lookup reached `bridge` and its `reason`. If it did not, check `sys_get_info.remote_dns`, `remote_dns_adapter_error` and `remote_dns_inactive`, and that `LD_PRELOAD` reaches the process |
| HTTP `403`, `CONNECT tunnel failed, response 403` | A proxy destination denial, not a DNS failure. Check the reason with `proxy_status` |
| Ambiguous messages such as `a transport-level failure (DNS, connection, or TLS handshake)` | Do not conclude DNS failure from the message alone; check the actual denial reason with `proxy_status` |
| Whether a process loaded the adapter | Check the PID's environment and whether `/proc/<pid>/maps` contains `libbackscratcher_dns` |
| Queries passing through the hook or the DNS server of `--remote-dns-listen` | Setting `BACKSCRATCHER_DNS_TRACE=1` at startup logs host names and address families (record types for the DNS server) to standard error (below) |

Read the output of `BACKSCRATCHER_DNS_TRACE=1` as follows.

- The adapter writes an entry before the query is sent, so queries that fail or get no answer are logged too. An empty value logs nothing.
- The DNS server of `--remote-dns-listen` follows the environment of `backscratcher` itself and logs the response to each query as `remote DNS: <type> <name> -> <response code> answers=<count> truncated=<true or false>`. An empty value logs nothing.
- Queries falling back to the target's resolver log an extra line: `backscratcher-dns: fallback getaddrinfo <host> family=<n>`.
- In code-server patched-copy mode, `copilot-runtime` entries appear in code-server output as `[CLI subprocess] backscratcher-dns: getaddrinfo <host> family=<n>`. Including the agent-host copy, there are two lines per query.
- Entries carry no time, so correlate them by comparing output before and after an action.

Use the same allowed URL (for example `https://api.github.com/zen`) to separate HTTP `403` from resolution failures.

## Verified scope

"OL10 container" in the table is an Oracle Linux 10.2 / x86_64 / glibc 2.39 Podman container (`--network none`, no external route) reached over SSH.

Table: Verified scope on Linux targets

| Target | Status | Method and environment |
| --- | --- | --- |
| Resolution relay (IPv4/IPv6, canonical names, service names, numeric IPs, localhost, NXDOMAIN, `AI_NUMERICHOST`, relay-unavailable errors, 24 concurrent lookups, child inheritance) | Verified | Automated tests, OL10 container |
| `dns_status` and `remote_dns_lookup` (resolved, name not found, timeout, failure, limit strings; adapter socket and Windows DNS server paths; no `dns_status` without `--remote-dns` on `bridge`) | Verified | Automated tests (`internal/remotedns`, `internal/bridge`) |
| `--remote-dns-allow-host` and `--remote-dns-deny-host` (unrestricted when empty, deny wins over allow, host names before resolution, CIDRs after, no-port matches all / port matches 53 only, `unix:` refused, `--remote-dns` required, `dns_status` `allow_hosts`/`deny_hosts`/`denied`/`denied by host rules`, `ERR NONAME`, IPv4-mapped unmapping) | Verified | Automated tests (`internal/remotedns`, `internal/bridge`) |
| `--remote-dns-fallback` (resolves `/etc/hosts` when client lacks name; `EAI_NONAME` without flag; user-set `BACKSCRATCHER_DNS_FALLBACK` ignored; `EAI_AGAIN` on timeout; client answer wins; trace line) | Verified | Automated tests. CI `dns-lib` job (amd64 and arm64, AlmaLinux 8 (glibc 2.28) container and GitHub runner glibc) |
| `--remote-dns-fallback` option checks (error without `--remote-dns`, error on non-Linux targets) | Verified | Automated tests (CI: `ubuntu-latest`, `windows-latest`, `macos-latest`) |
| Fallback for names only in target internal DNS (client not-found name resolved via `/etc/resolv.conf` `nameserver`; `EAI_NONAME` without flag) | Verified | Automated test. CI `dns-lib` job (amd64 and arm64, AlmaLinux 8 (glibc 2.28) container; DNS server inside test) |
| Name resolution in `exec_run` and `job_start` processes | Verified | OL10 container |
| With the HTTP proxy (HTTPS to allowed destination succeeds; unlisted destination resolves and is denied with `403`) | Verified | OL10 container |
| Disconnect cleanup (reclaiming temporary directory and running jobs) | Verified | Automated tests, OL10 container |
| Building on the target (compiling and loading embedded source) | Verified | OL10 container |
| Prebuilt adapters (amd64 and arm64 loading and hook behavior on glibc 2.28 and newer glibc) | Verified | CI (AlmaLinux 8 container and GitHub runners) |
| Adapter placement by `deploy.sh` (placement, hash comparison on update, load check, musl exclusion, removal of unloadable adapters) | Verified | Podman containers (Oracle Linux 10, Oracle Linux 8, Alpine) |
| Rejection of invalid adapters (wrong format, architecture, or version, including `backscratcher_dns_adapter_v2`) | Verified | Automated tests |
| Copilot CLI (terminal) built-in Web Fetch (fails without remote-dns, succeeds with it) | Verified | OL10 container, Copilot CLI 1.0.83 |
| Node.js (`dns.lookup()` succeeds; `dns.resolve4()` is out of scope with `ECONNREFUSED`) | Verified | OL10 container |
| code-server patched-copy mode (original files retained, modified files rejected, cleanup after syntax errors, unchanged behavior when disabled, two-session isolation, rejection of unsafe permissions, links, and stale sockets) | Verified | Automated tests |
| Patched-copy mode in operation (adapter loaded into extension host, agent host, and bundled `copilot-runtime`; resolution in Chat-launched Node child; terminal Copilot CLI Web Fetch; in-editor Copilot Chat responses) | Verified | OL10 container, code-server 4.144.0 |
| In-editor Copilot Chat, Copilot harness (Copilot SDK): built-in `web_fetch` resolves via hook in `copilot-runtime` and succeeds over proxy (one trace entry per fetch) | Verified | OL10 container, code-server 4.144.0, UI driven from Chrome for Testing 148 |
| In-editor Copilot Chat, Local harness (extension host traffic goes through HTTP proxy; no hook queries observed) | Verified | Same as above |
| Patched-copy mode on arm64 | Unverified | Archive inspection only |
| Name resolution relay on an arm64 Linux target over SSH (`getent ahosts` resolution and no-such-name, `dns_status`) | Verified | CI (`ssh-e2e.test.sh` in `skills` job: sshd in an Oracle Linux 10 container on Docker Engine of `ubuntu-24.04-arm` and `ubuntu-latest`) |
| Continuing without the adapter (unusable `--remote-dns-library`, `remote_dns_adapter_error`/`remote_dns_inactive` in `sys_get_info`, stderr and audit log, `notice` in `dns_status`, no env vars set, startup error with `--remote-dns-require`, non-Linux error, musl detection) | Verified | Automated tests (`internal/remotedns`, `cmd/backscratcher`; CI: `ubuntu-latest`, `ubuntu-24.04-arm`, `windows-latest`, `macos-latest`) |
| Adding `GODEBUG=netdns=cgo` (appending to existing value, keeping `netdns` in session/call `env`, not added without adapter) | Verified | Automated tests (`internal/remotedns`, `internal/tools`) |
| `--remote-dns-configure` and `remote-dns cleanup` on Linux (in-place rewrite of temp file for `/etc/resolv.conf`, symlink target, keeping `search`/`options`, save/restore, no restore if changed externally, cleaning dead processes while keeping live ones, rejecting non-private state dir, non-root and non-53 errors) | Verified | Automated tests (`internal/remotedns`; CI: `ubuntu-latest`, `ubuntu-24.04-arm`) |
| musl target with `--remote-dns-listen 127.0.0.1:53` and `--remote-dns-configure`: `CGO_ENABLED=0` Go, Node.js `dns.resolve4`, and busybox `nslookup` resolve client-only name; `sys_get_info`/`dns_status` output; `/etc/resolv.conf` restored after session | Verified | `remote-dns-musl.test.sh`. Alpine `node:24-alpine` container (`--network none`, root). CI `skills` job (`ubuntu-latest` amd64, `ubuntu-24.04-arm` arm64, Docker Engine; `ok   remote-dns:` lines in CI log), Podman 4.9.4 container (x86_64) |
| Relaying through `/etc/resolv.conf` with `--remote-dns-listen` and `--remote-dns-configure` on a glibc target | Unverified | None (only adapter path and musl target checked) |
| setuid programs | Unverified | None |
| `--remote-dns-configure` on Linux distributions not in CI (Debian, Ubuntu, Fedora, openSUSE, and others) | Unverified | None (CI covers Oracle Linux 10, Debian 13, AlmaLinux 8, and Alpine containers and the GitHub runners) |
| `/etc/resolv.conf` managed by systemd-resolved (symlink to stub resolver), NetworkManager, or `resolvconf` regenerating the file | Unverified | None |
| Precedence when `/etc/nsswitch.conf` `hosts` lists entries before `dns`, and `nscd` cache | Unverified | None |

Windows targets were verified on a Windows 11 Enterprise (build 26300, amd64) Hyper-V virtual machine on an Internal switch only, with no DNS server and no route to the internet. The client was a `bridge` on Windows 11 (build 26300), through OpenSSH_for_Windows 9.5p2 `sshd`.

Table: Verified scope on Windows targets

| Target | Status | Method and environment |
| --- | --- | --- |
| DNS server responses (UDP/TCP, CNAME, NXDOMAIN vs. NODATA, NODATA for other types, rejection of invalid names and non-loopback addresses, SERVFAIL before attach, listener release on disconnect) | Verified | Automated tests (CI: `windows-latest` (Windows Server 2025), `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux)) |
| `Resolve-DnsName -Server 127.0.0.1` (UDP/TCP; missing name gives `DNS name does not exist`) | Verified | Windows 11 virtual machine |
| OS resolver through the NRPT rule (.NET, Node.js `dns.lookup`, `curl.exe`, `ping`, `net_check` succeed with rule and default route; fail without rule; WSANO_DATA without route) | Verified | Windows 11 virtual machine |
| Node.js `dns.resolve4` (succeeds without NRPT rule) | Verified | Same (Node.js bundled with code-server 4.144.0) |
| Combined with the HTTP proxy (`curl.exe --ssl-revoke-best-effort` succeeds to allowed destination) | Verified | Same |
| Failure cases (second session on same address stops at startup; leftover rule causes immediate lookup failure) | Verified | Same |
| Next hop of default route (loopback, on-link, or non-forwarding host all allow `getaddrinfo` without external egress; direct outbound connections time out after ~21 s) | Verified | Same |
| Persistence of settings (after reboot, `Add-DnsClientNrptRule` remains while volatile key, volatile `DnsPolicyConfig`, and ActiveStore route disappear; DNS Client follows volatile rules immediately) | Verified | Same |
| `--remote-dns-configure` (adding volatile rule and loopback default route, resolution across clients, removal on exit or client kill, cleanup at next start and reboot after target kill, cleanup of a persistent rule added by hand with `Add-DnsClientNrptRule` (whose comment is `backscratcher-remote-dns` alone), skipping route when one exists) | Verified | Same |
| Manual procedure (adding and removing volatile rule, route, and created `DnsPolicyConfig` key) | Verified | Same |
| Cleanup logic (removing dead-process rules, keeping live-process rules, ignoring other comments, removing empty volatile key, watcher removing only own session's rule), Job Object-detached child detecting parent exit, `remote-dns cleanup` arguments and the error on systems other than Windows and Linux | Verified | Automated tests (`internal/remotedns`, `internal/proc`, `cmd/backscratcher`). CI (GitHub Actions `windows-latest`; registry tests use test key under `HKCU`, real NRPT rule/route/cache flush replaced); the error on systems other than Windows and Linux on `macos-latest` and `macos-26-intel` |
| Cleanup by watcher after forced exit and `remote-dns cleanup` with real NRPT rule and loopback default route; watcher leaving sshd's Job Object | Unverified | None |
| Non-administrator connecting user (Users, Power Users): DNS server listens and `Resolve-DnsName`/`dns.resolve4` succeed; `--remote-dns-configure` and manual procedure refused without changing OS settings | Verified | Same (connecting user not in Administrators) |
| Processes started from code-server integrated terminal (Node.js `dns.lookup` and .NET resolve through client with `--remote-dns-configure`) | Verified | Same (code-server 4.144.0, operated from a browser) |
| code-server server process (installing another extension version resolves `open-vsx.org` through client) | Verified | Same |
| code-server extension host (GitLens 19.5.0 resolves hosts through client at startup; no patched-copy mode needed) | Verified | Same |
| `nslookup` (fails without server argument; succeeds with `127.0.0.1`) | Verified | Same |
| Copilot CLI and Copilot Chat on Windows targets | Verified | Windows 11 VM (default gateway), backscratcher v20261208.1.0 (`--remote-dns-configure`), code-server 4.144.0 in-editor Copilot Chat, Copilot CLI 1.0.123 (Windows build, SHA-256 checked against GitHub digest): signed in, answered, and fetched `https://example.com`. Zero DNS traffic on NIC during post-flush resolution (`pktmon`). Copilot CLI Web Fetch used the client HTTP proxy |
| Name resolution in an IPv6-only environment | Unverified | None |
| Windows Server real machines, arm64 real machines (targets over SSH) | Unverified | None |

## Limitations

- See [Windows targets](#windows-targets) for conditions and limits specific to Windows targets.
- The adapter relays only `getaddrinfo` of Linux/glibc targets (the bridge supports backscratcher's supported operating systems). musl (such as Alpine), static binaries, setuid execution ignoring `LD_PRELOAD`, custom DNS implementations, Go programs built with `CGO_ENABLED=0`, Node.js `dns.resolve*`, `gethostbyname`, and reverse lookups are out of scope of the adapter, and no adapter for musl is built.
- Of the paths out of scope of the adapter, all except reverse lookups can be relayed by the DNS server and `--remote-dns-configure` (root) ([Results by resolution path on Linux](#results-by-resolution-path-on-linux)). The DNS server relays only A and AAAA, so reverse lookups cannot be relayed.
- `--remote-dns-configure` (Linux) rewrites only the content of `/etc/resolv.conf` and does not modify `/etc/hosts`, `/etc/nsswitch.conf`, or `nscd`/`systemd-resolved` caches. Where a DHCP client, NetworkManager, `resolvconf`, or similar rewrites `/etc/resolv.conf`, the rewrite can be overwritten and is then not restored on exit.
- `--remote-dns-configure` (Linux) does not create a missing `/etc/resolv.conf`; without it, startup stops with an error. Original lines other than `search`, `domain`, and `options` (such as `sortlist`) are not used while the file is rewritten.
- With `--remote-dns-configure` (Linux), a forced exit leaves the change in place ([Rewriting `/etc/resolv.conf`](#rewriting-etcresolvconf---remote-dns-configure)). If the process ID has been reused by another process, the change is cleaned up unless the start time shows the same process.
- Name resolution by browser Web extensions is out of scope because they do not run as processes on the target.
- Name resolution that does not go through `getaddrinfo` (a program querying a DNS server directly) is out of scope for the adapter. Whether Copilot SDK internal processing other than `web_fetch` and extension-host extension lookups fall into this category has not been checked.
- By default no name or address is refused. The rules of `--remote-dns-allow-host` and `--remote-dns-deny-host` apply only to relayed lookups ([Allowing and refusing names to resolve](#allowing-and-refusing-names-to-resolve)).
- Without `--remote-dns-fallback`, target-specific hosts entries and names existing only in target internal DNS cannot be resolved.
- Even with `--remote-dns-fallback`, the connecting machine's answer is used when its network has the same name. For when the target's resolver is asked, see [Fallback to the target's resolver](#fallback-to-the-targets-resolver).
- `--remote-dns-fallback` applies only to the adapter on Linux targets, not to Windows targets or DNS server queries on `--remote-dns-listen`.
- The client uses Go's standard resolver, not every OS libc/NSS behavior. It supports IPv4/IPv6, canonical names, and service names, but is not a complete libc replacement.
- The target serves up to 64 queries at once (adapter socket and DNS server combined). Excess queries are dropped (UDP) or have their connection closed (TCP and adapter socket). Refusals are recorded in the target audit log as `remote_dns_limit` (with `count`; the first at once, later ones once a minute and when the session ends).
- The channel has 64 streams per session, shared with the other features. Of these, 8 slots are reserved exclusively for `remote-dns`, keeping at least 8 concurrent slots even when all 56 non-DNS slots are saturated (and up to 64 total using idle shared slots).
- When all 64 streams are in use, the target or `bridge` refuses the query. A refusal by `bridge` is logged on its standard error and appears in `dns_status` as a `denied` event with `connection limit reached`. A refusal by the target is recorded only in the target audit log ([dns_status (bridge)](#dns_status-bridge)).
- Each query is limited to about 3 seconds. Timeouts and unavailable relays fail, with or without `--remote-dns-fallback`.
- There is no cache.
- The adapter socket is available to the same user.
