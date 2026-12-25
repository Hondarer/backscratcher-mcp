# Deploying CLI coding agents in an isolated environment

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/coding-agents.md](../ja/coding-agents.md)) is the single source of truth (SSOT) and takes precedence if they differ.

The Copilot, agy, Claude Code, Codex, and Grok CLIs can be used through SSH relays even in isolated environments where the target cannot reach the internet directly.  
This guide describes deploying the CLIs into a target user's directories and running them from the [code-server](code-server.md) terminal.  
See the tables in [Verified scope](#verified-scope) for the verification status across major CLI coding agents.

With [BYOK](#byok-models-the-user-provides) (a model the user provides), Copilot CLI and the in-editor Copilot Chat work without a GitHub sign-in.

The code-server skill does not automatically install or authenticate CLI coding agents.  
An agent workflow scaffold is available in the [backscratcher-coding-agents skill](../../.agents/skills/backscratcher-coding-agents/SKILL.md). It does not include installers for individual CLIs.

## Connection architecture

The target must be reachable over SSH stdio, and the local client must be able to reach the authentication services and AI APIs.  
Direct internet access from the target and changes to its service configuration are not required.  
Required traffic must be relayable over SSH; this does not provide fully offline inference.

```mermaid
flowchart LR
    Browser[Local browser] -->|Local forward| Editor[Target code-server]
    Editor --> Terminal[CLI coding agent in terminal]
    Terminal --> Proxy[Target HTTP proxy]
    Proxy -->|SSH stdio| Bridge[Local backscratcher bridge]
    Bridge --> API[Authentication services and AI APIs]
```

Figure: Connection architecture for coding agents on a target

Use `transfer_push` for CLI binaries, dependencies, and configuration.  
Transfers and command execution change the target, so start it with `--allow-write`.  
[Port forwarding](port-forward.md) provides browser access, while the [client HTTP proxy](client-proxy.md) provides outbound CLI traffic.

## Registration and network routing

`backscratcher register` prints the registration command or setting ([Generating registration commands](client.md#generating-registration-commands-register)).  
A long setting that includes the proxy options can be written in a [profile](client.md#connection-profiles-profile) and given with `--profile`, so that it is not repeated.

Combine the code-server registration options with the proxy options.  
The following `api.vendor.example` and `auth.vendor.example` are placeholders; replace them with destinations required by the CLI version and authentication method.

```bash
backscratcher bridge --proxy \
    --proxy-allow-host 'api.vendor.example:443' \
    --proxy-allow-host 'auth.vendor.example:443' \
    --forward-local-allow-host '127.0.0.1:80[0-7]?' -- \
    ssh -T target /path/to/backscratcher --mcp \
    --allow-write --permit-proxy --permit-forward-local
```

code-server launched through `job_start` receives `HTTP_PROXY`, `HTTPS_PROXY`, and their lowercase variants, which terminal children normally inherit.  
Enable the proxy before starting code-server.  
Check that the CLI supports an authenticated HTTP proxy and that shell configuration does not override these variables.  
Proxy URLs contain credentials: do not print them with `env` or `printenv`.

`backscratcher` does not change `NO_PROXY` and passes it on as is.  
When `HTTP_PROXY` or `HTTPS_PROXY` is set, `start` of code-server keeps the existing entries of `NO_PROXY` and adds those of `127.0.0.1`, `localhost`, and `::1` that are missing ([Installing additional extensions](code-server.md#installing-additional-extensions)).  
If an external API matches `NO_PROXY`, the CLI attempts a direct connection without using the proxy, so review `NO_PROXY` for the target.  
Allow destinations for login, token refresh, and required additional features as well as inference.  
Use `proxy_status` to investigate denials.

TLS traffic after HTTP CONNECT is not decrypted.  
Custom networking implementations and plain HTTP Upgrade require separate compatibility checks.

## Deploying CLIs

1. Check the target OS, CPU, libc, and free space. A Linux x86_64 startup check does not validate Windows or arm64.
2. Fetch target-compatible distributions on the client and record versions, sources, and SHA-256 hashes. Verify official signatures or hashes when available.
3. Use `transfer_push` to place files in a dedicated directory, such as `~/.local/share/backscratcher-coding-agents/<CLI>/<version>/`, and verify SHA-256 again on the target. Check executable permissions, runtimes, and shared libraries.
4. Run `--version` and `--help` using absolute paths first, without changing the user's PATH or shell startup files.
5. Launch interactively in the code-server terminal. After authentication, verify inference, editing, and command execution in a small test directory.

If a local command is a symbolic link, transfer its actual executable and required companion files.  
An npm entry point alone is insufficient: include target-compatible dependencies and a supported Node.js runtime.  
Do not assume code-server's bundled Node.js is suitable.  
Self-updates and automatic tool downloads introduce additional network and dependency requirements; use pinned versions for initial validation.

## Authentication and CLI-specific checks

Table: CLI-specific checks

| CLI | Installation and authentication checks |
| --- | --- |
| Copilot | Distinguish native and npm distributions. npm requires Node.js 22 or later. Consider device code authentication or supported tokens for remote environments |
| agy | Record the distributor and version to distinguish similarly named commands. Verify authentication, runtime requirements, and proxy support in the selected version |
| Claude Code | Check native distributions and OS requirements. HTTP/HTTPS proxies are supported. Configure destinations for the authentication method and model provider |
| Codex | Check target-specific distributions and companion helpers. Select ChatGPT or API key authentication and verify headless login and sandbox requirements |
| Grok | Pin the distributor and version because multiple CLIs use this name. Verify login, API access, proxy support, and helper processes in the selected version |

This example applies to CLIs supporting device code authentication.  
The bridge relays TLS traffic without decrypting it.

```mermaid
sequenceDiagram
    participant CLI as Target CLI
    participant Bridge as Local bridge
    participant Auth as Authentication service
    participant User as User browser
    CLI->>Bridge: Start device authorization through proxy
    Bridge->>Auth: Authorization request
    Auth-->>Bridge: Verification URL and temporary code
    Bridge-->>CLI: Relay authorization details
    CLI-->>User: Show URL and temporary code
    User->>Auth: Sign in and approve
    CLI->>Bridge: Check authorization completion
    Bridge->>Auth: Request token
    Auth-->>Bridge: Token
    Bridge-->>CLI: Relay TLS traffic that carries the token
```

Figure: Communication example of device code authentication

Device code authentication can use the local browser, but the remote CLI must also reach the authentication server.  
With browser login returning to `localhost`, the browser's localhost and the target's localhost are different machines.  
Therefore, use a supported device flow or a separate local forward for the callback port.

For Copilot CLI, run `/login`, choose the account (`GitHub.com`), and choose `Sign in with a device code`.  
Do not use `Sign in with your browser`, which returns to the target's localhost.

On targets without secure storage such as a keychain (containers and minimal Linux), the CLI shows `System vault not available` after authentication and asks whether to store the token in plain text in `~/.copilot/config.json` (mode 600).  
Declining cancels the sign-in.  
In disposable validation environments you can choose `1. Yes, store in plain text (insecure)`, whereas on shared or long-lived targets you should confirm with the user whether plain-text storage is acceptable.  
GitHub authorization can be revoked separately under Applications in GitHub settings.

The user performs authentication.  
Keep API keys and tokens out of documentation, tool arguments, conversations, and validation logs.  
Avoid copying an entire home directory containing credentials.  
CLIs running as the same target user may share credentials and conversation history.  
For separate accounts, check the CLI's supported configuration isolation mechanism.

Official references: [Copilot installation](https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/install-copilot-cli), [Copilot authentication](https://docs.github.com/en/copilot/how-tos/copilot-cli/set-up-copilot-cli/authenticate-copilot-cli), [Claude Code setup](https://code.claude.com/docs/en/setup), [Claude Code networking](https://code.claude.com/docs/en/network-config), and [Codex authentication](https://learn.chatgpt.com/docs/auth?surface=cli).

## Isolation and shutdown

The isolation boundary is the target OS, container, and file permissions.  
File operations and commands executed inside code-server do not pass through backscratcher's MCP tool path restrictions, command restrictions, or approval handling, and are not recorded as MCP operations.  
Proxy logs record destinations and outcomes; they do not audit CLI actions.

Prompts and code may be sent to external services.  
Execution inside an isolated environment does not imply that data stays there.  
A CLI's own sandbox may also depend on kernel features or container configuration unavailable on the target.

When the MCP connection ends, code-server, the proxy, and forwards are stopped.  
A CLI running interactively in a code-server terminal ends when the terminal closes, even though the terminal shell runs in a session separate from backscratcher (see the verified scope).  
Descendants detached from the terminal, for example with `nohup` or `setsid`, may survive; do not assume every process is reclaimed.  
Installed binaries, credentials, history, and work files are not deleted on disconnect.

## Built-in tools that need name resolution

The HTTP proxy does not relay DNS itself.  
Proxy-aware programs pass the hostname to the proxy, and it is resolved on the client side.  
Built-in tools that resolve names on the target before connecting fail on targets without DNS.

Copilot CLI's built-in Web Fetch also resolves names before connecting, failing with `WebFetchBlockedUrlError: failed to lookup address information: Name or service not known`.  
Adding destination rules does not fix it.  
Enable [remote-dns](remote-dns.md) on both ends before starting code-server.  
The `backscratcher-connect` skill deploys the shared library for name resolution (the adapter) on the target and gives the path for `--remote-dns-library`.

- A denial (HTTP 403, `CONNECT tunnel failed, response 403`) is not a DNS failure. Check the reason with `proxy_status`.
- Work running in VS Code extension or agent hosts, such as the in-editor Copilot Chat, needs the code-server [patched-copy mode](remote-dns.md#extension-and-agent-hosts-in-code-server).
- Proxy-aware alternatives such as `curl` still need explicit rules for the required hosts and ports.

## Copilot destinations

Table: Copilot destinations

| Purpose | Destinations | Notes |
| --- | --- | --- |
| Login, API, and inference | `github.com:443`, `api.github.com:443`, `*.githubcopilot.com:443`, `copilot-proxy.githubusercontent.com:443` | Needed to use Copilot |
| Copilot Chat BYOK model catalog (`https://main.vscode-cdn.net/extensions/copilotChat.json`) | `main.vscode-cdn.net:443` | Needed only to fetch the catalog |
| Installing Copilot CLI on the target for a VS Code "New Copilot CLI Session" | `gh.io:443`, `raw.githubusercontent.com:443`, `release-assets.githubusercontent.com:443` | When not allowed, the installation fails with `403` |
| Copilot CLI auto-update | `release-assets.githubusercontent.com:443` | When not allowed, the CLI shows `Error auto updating: TypeError: fetch failed` at startup and the proxy history records a denial of this destination. CLI use is unaffected |

At startup, the in-editor Copilot Chat fetches the known-model catalog for [BYOK](#byok-models-the-user-provides) from `main.vscode-cdn.net` ([fetching implementation](https://github.com/microsoft/vscode/blob/main/extensions/copilot/src/extension/byok/vscode-node/byokContribution.ts)).  
When not allowed, `Failed to update known models list` is logged.  
To allow fetching the catalog, add `--proxy-allow-host main.vscode-cdn.net:443`.  
In a running session, [`proxy_rules_update`](client-proxy.md#proxy_rules_update-bridge) can apply it too.  
Telemetry and experimentation hosts (such as `mobile.events.data.microsoft.com` and `default.exp-tas.com`) are not needed.

## BYOK (models the user provides)

BYOK (Bring Your Own Key) runs inference on a model endpoint and API key the user provides.  
Both Copilot CLI and the in-editor Copilot Chat can use BYOK models without signing in to GitHub.  
Features that need GitHub authentication (Copilot CLI `/delegate`, the GitHub MCP server, inline completions in Chat, and so on) are unavailable.  
Inference requests and prompts go to the configured endpoint.

As with other traffic, `bridge` relays the target's route to the endpoint.  
Use a [remote forward](port-forward.md) for an endpoint on the client or inside the closed network, and an allowed destination of the [HTTP proxy through the client](client-proxy.md) (for example `<resource>.openai.azure.com:443`) for an external one.

### Copilot CLI

Write the endpoint in `providers.json` and point the `COPILOT_PROVIDERS_CONFIG` environment variable at it.  
With `COPILOT_OFFLINE=true`, the CLI does not contact GitHub's servers (telemetry included).  
The following is an Azure OpenAI example.  
Replace `apiKey` with the real key and restrict the file to the user.

```json
{
  "providers": [
    {
      "name": "myazure",
      "type": "azure",
      "baseUrl": "https://<resource>.openai.azure.com/openai",
      "apiKey": "<API key>",
      "azure": { "apiVersion": "2024-10-21" }
    }
  ],
  "models": [
    { "id": "gpt", "provider": "myazure", "wireModel": "<deployment>", "modelId": "gpt-4.1" }
  ]
}
```

Select the model with `--model myazure/gpt` at startup (`/model` during a session).  
With `type: azure`, the CLI sends the key in the `api-key` header to `<baseUrl>/deployments/<wireModel>/chat/completions?api-version=<apiVersion>`.  
Adding `"wireApi": "responses"` to the provider switches to the Responses API (`<baseUrl>/responses?api-version=...`).  
For the Responses API, set `apiVersion` to 2025-03-01-preview or later; with 2024-10-21 the request returns 404 and the CLI reports that the model was not found.

The model and endpoint must support tool calling and streaming ([Using BYOK models](https://docs.github.com/en/copilot/how-tos/copilot-cli/customize-copilot/use-byok-models)).  
One Copilot CLI request is about 12,000 tokens, including the system instructions and tool definitions (measured with Copilot CLI 1.0.125).  
If the capacity of the Azure OpenAI deployment (tokens per minute) is smaller, the CLI keeps retrying on 429 responses without showing them, and no answer comes back.  
Tool use sends several requests a minute, so plan for a capacity of at least 30,000 tokens per minute.

### In-editor Copilot Chat

1. From the chat model picker, choose "+", then "Add Models" in the language models view, and pick a provider (Azure, OpenAI, Custom Endpoint, and so on).
2. Enter a group name and the API key. `User/chatLanguageModels.json` in the user data opens.
3. Fill in `id`, `name`, and `url` of `models`, and save. For Azure, `url` is the deployment's Chat Completions URL (for example `https://<resource>.openai.azure.com/openai/deployments/<deployment>/chat/completions?api-version=2024-10-21`).
4. Reload the page in the browser. The registered model appears in the picker.

For URLs outside `*.openai.azure.com`, Chat sends the key in an `Authorization: Bearer` header.

The key is stored as a secret in secure storage, and `apiKey` in the file holds only a reference (`${input:chat.lm.secret...}`).  
`apiKey` accepts only this reference.  
Enter the key in the UI and do not write it in the file.  
A value written directly is not used as a key; with the Azure provider, a Microsoft account sign-in (Entra ID authentication) is requested instead.

Without a sign-in, the chat box shows "Set BYOK utility models", and utility tasks (such as generating progress messages) do not run.  
Choose "Configure" there and set `chat.byokUtilityModelDefault` to "Main Agent Model" (`mainAgent`): the utility tasks then use the selected BYOK model and the notice disappears.  
Their requests go to the same endpoint.  
To use separate models for the utility tasks, set `chat.utilityModel` and `chat.utilitySmallModel` to registered BYOK models.

### HTTPS endpoints and the proxy

With the client HTTP proxy, the CLI and code-server on the target follow `HTTPS_PROXY` and go through the client with `CONNECT`; TLS runs between the target process and the endpoint, so the endpoint certificate is verified on the target.  
Certificates from public CAs (such as Azure OpenAI) need no extra setting.  
For an endpoint whose certificate comes from a CA the target does not trust, such as a company CA, pass the CA certificate as follows:

- **Copilot CLI**: place the CA certificate (PEM) on the target and start the CLI with `NODE_EXTRA_CA_CERTS` set to its path. On both the Windows and Linux builds, it fails certificate verification without the variable and answers with it.
- **In-editor Copilot Chat (Linux)**: `NODE_EXTRA_CA_CERTS` is not used. Create a file in the user's area that joins the target's default certificate bundle (on Ubuntu, `/etc/ssl/certs/ca-certificates.crt`) and the CA certificate, and set `SSL_CERT_FILE` to its path in the `env` of the `job_start` that starts code-server.
- **In-editor Copilot Chat (Windows)**: neither `NODE_EXTRA_CA_CERTS` nor `SSL_CERT_FILE` is used, and the request fails with `unable to verify the first certificate`. With the CA registered in the Windows certificate store (Trusted Root Certification Authorities of the local computer), it connects without any environment variable. Registering needs administrator rights and leaves a setting on the target, so backscratcher does not do it; when needed, register it with the consent of the target's administrator.

When the endpoint host name is `localhost`, the in-editor Copilot Chat connects directly to `localhost` on the target without the proxy, even with `HTTPS_PROXY` set. Use a remote forward for endpoints on the client.

## Clipboard copying fails only inside Copilot CLI

Use this when copying works in an ordinary terminal, but inside Copilot CLI's interactive screen `Copied` appears without updating the clipboard.

While mouse support is enabled, Copilot receives mouse input, so dragging cannot create a code-server selection.  
Shift+drag or `Ctrl+Shift+C` does not copy either.

Table: Copilot CLI copy methods

| Method | Steps | Limitations and suitable cases |
| --- | --- | --- |
| Copy the visible area from the Command Palette (recommended) | Press `Ctrl+Shift+P`, run `Terminal: Select All`, then `Terminal: Copy Selection`. Paste into an editor outside the browser and trim it | In Copilot CLI, only the area currently shown on screen (including frames and status lines) is copied; conversation outside the screen is not. Scroll with the wheel first to copy that view. Partial selection is impossible. Bind keys to both commands for frequent use |
| Save with `/share` | Save the conversation to a file, open it in the editor, and copy | Suits partial selection and long output that does not fit on the screen |
| Disable mouse handling | Resume with `copilot --continue --no-mouse` and select with the mouse | Wheel scrolling and other interactions degrade |

The recommended method keeps Copilot's mouse interactions such as wheel scrolling.  
Do not treat the `Copied` notification as success; verify by pasting outside the browser.  
Related reports are [Copilot CLI issue #2082](https://github.com/github/copilot-cli/issues/2082) (the `mouse: false` workaround, and the clipboard staying unchanged after `Copied`) and [code-server issue #7938](https://github.com/coder/code-server/issues/7938) (selection and copy problems caused by TUI mouse handling).

If copying also fails in an ordinary terminal, the cause is different; check the browser's clipboard permission and access URL.  
See the [Copilot CLI reference](https://docs.github.com/en/copilot/reference/copilot-cli-reference/cli-command-reference) for related commands and settings.

## Verified scope

### Copilot CLI

Validation environment: Copilot CLI 1.0.83 (`copilot-linux-x64.tar.gz` from [github/copilot-cli v1.0.83](https://github.com/github/copilot-cli/releases/tag/v1.0.83), SHA-256 `ffbe1c429664b8a05efed67ecdb467123e40fcaa3c6c14ef9a98ba74da4687b7`), code-server 4.144.0, and an Oracle Linux 10.2 / x86_64 / glibc 2.39 Podman container started with `--network none` (no external route).  
The connection path is an in-container sshd reached through `ProxyCommand` (`podman exec -i` stdio relay).  
The "Operations" row of the table is verified via direct `podman exec -i` connection to a container with the same configuration, in the terminal of code-server started in the [remote-dns](remote-dns.md) patched-copy mode.  
The procedure in [Clipboard copying fails only inside Copilot CLI](#clipboard-copying-fails-only-inside-copilot-cli) is verified with Copilot CLI 1.0.83, code-server 4.144.0, and Microsoft Edge.  
The copied range was verified by copying from Chrome for Testing 148 (WSLg) to the Windows clipboard.

Table: Copilot CLI verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Deployment (transfer, hash verification, dependency checks) | Verified | Oracle Linux 10.2 Podman container environment above |
| Startup (`--version`, `--help`) | Verified | Oracle Linux 10.2 Podman container environment above |
| Terminal (rendering, input, Ctrl-C, resizing) | Verified | Oracle Linux 10.2 Podman container environment above (inside code-server) |
| Clipboard (copying via the [Command Palette method](#clipboard-copying-fails-only-inside-copilot-cli)) | Verified | Oracle Linux 10.2 Podman container environment above (copying from code-server terminal to outside the browser) |
| Authentication (device code login via a separate browser) | Verified | Oracle Linux 10.2 Podman container environment above |
| Authentication (retaining authentication after credential expiry) | Verified | An Oracle Linux 9.8 container attached only to an internal network with no route outside (Podman, reached through a jump container with `ProxyCommand` and `ssh -W`). About 24 hours after signing in to Copilot CLI 1.0.123 with a device code, `copilot -p "hello"` answered through the client HTTP proxy of backscratcher v20261208.1.0 alone, without asking to sign in again |
| Inference (responses arriving only through the bridge with direct target egress blocked) | Verified | Oracle Linux 10.2 Podman container environment above |
| Built-in Web Fetch (target without DNS together with [remote-dns](remote-dns.md)) | Verified | Oracle Linux 10.2 Podman container environment above |
| Operations (file creation/editing after approval, read-only commands) | Verified | Oracle Linux 10.2 Podman container environment above (direct `podman exec -i` connection, code-server terminal in remote-dns patched-copy mode) |
| Shutdown (MCP disconnect terminates and removes target `backscratcher`, code-server tree, terminal shells, Copilot CLI, listening ports, and DNS/proxy temp dirs; installed files, credentials, and work files remain) | Verified | Oracle Linux 10.2 Podman container environment above |
| SSH connections over ordinary TCP | Verified | An Oracle Linux 9.8 container attached only to an internal network with no route outside (Podman, reached through a jump container with `ProxyCommand` and `ssh -W`), connected with `ssh`. Copilot CLI 1.0.123 in the code-server terminal signed in with a device code and answered through the client HTTP proxy alone |
| Multiple connections (startup, authentication state, disconnect effects across connections) | Verified | A second connection to the same container (through the sshd of the VS Code skill) used the signed-in state, and answers still came after the first connection ended with `session stop` |
| Authentication and conversational responses with only the four "Login, API, and inference" [destinations](#copilot-destinations) allowed | Verified | Oracle Linux 10.2 Podman container environment above |
| Fetching the BYOK model catalog (`copilotChat.json`) | Verified | Oracle Linux 10.2 Podman container environment above. Fetched directly from the target after allowing `main.vscode-cdn.net:443` |
| Installing Copilot CLI on the target through a VS Code "New Copilot CLI Session" | Verified | See the [verified scope of the VS Code Remote - SSH connection](vscode-remote-ssh.md#verified-scope) |

### BYOK

The validation inference endpoint is a dummy Azure OpenAI-style server on the host (returning fixed text for Chat Completions and the Responses API, and tool calls on request).  
The target reaches it through a remote forward (target `127.0.0.1:18443` to the dummy on the client).  
For HTTPS validation, the dummy serves HTTPS with a certificate issued by a test CA and is reached through the client HTTP proxy (allowing only the dummy's host name and port).  
No GitHub sign-in is used.

Table: BYOK verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Copilot CLI 1.0.105 (`copilot-win32-x64.zip`, SHA-256 `34e16e9cf47de0e1534920171d6f39fa246638bddbb6ece820870b382bcc061a`): with and without `COPILOT_OFFLINE=true`, Chat Completions / Responses API, `-p` prompts, `--allow-all-tools` (`create`, `powershell`) | Verified | Windows 11 Enterprise (build 26300, amd64) Hyper-V virtual machine, run through `exec_run` |
| In-editor Copilot Chat (code-server 4.144.0, GitHub Copilot Chat 0.72.0): Azure BYOK model registration, answers, `create_file` and `read_file` | Verified | Same, operated from Chrome on the host |
| Linux build of Copilot CLI 1.0.105 (`copilot-linux-x64.tar.gz`, SHA-256 `aba1f06f27bc0447656647f76e0a4cf58b4b2a341c75ff04a750982b6aeb6bd2`): same checks as Windows (`create`, `bash`) | Verified | WSL 2 on the same virtual machine (WSL 3.0.3, Ubuntu 24.04, x86_64, glibc 2.39); target started via `ssh <target> wsl -d ubuntu -- <backscratcher> --mcp` |
| In-editor Copilot Chat (Linux build of code-server 4.144.0): same checks as Windows | Verified | Same, operated from Chrome on the host |
| Copilot CLI 1.0.105 (Windows and Linux) over HTTPS through the client HTTP proxy (fails without `NODE_EXTRA_CA_CERTS`, succeeds with it; `proxy_status` shows only the allowed destination) | Verified | Windows build on the VM above; Linux build in WSL 2 on the same VM (reached through WSL sshd with ProxyJump) |
| In-editor Copilot Chat (Linux build of code-server 4.144.0) over HTTPS through the client HTTP proxy (succeeds with `SSL_CERT_FILE`, fails with `NODE_EXTRA_CA_CERTS` alone; `localhost` bypasses proxy) | Verified | Same WSL 2, operated from Chrome on the host |
| In-editor Copilot Chat (Windows build of code-server 4.144.0) over HTTPS through the client HTTP proxy (fails with either `NODE_EXTRA_CA_CERTS` or `SSL_CERT_FILE`) | Verified | Virtual machine above, operated from Chrome on the host |
| In-editor Copilot Chat (Windows) with the CA registered in the local computer's `Root` certificate store (succeeds without environment variables) | Verified | Virtual machine above, operated from Chrome on the host |
| Utility models of in-editor Copilot Chat (Windows) with `chat.byokUtilityModelDefault` set to `mainAgent` | Verified | Same |
| Utility models of in-editor Copilot Chat (Linux) with `chat.byokUtilityModelDefault` set to `mainAgent` | Verified | code-server 4.144.0 (GitHub Copilot Chat 0.72.0) in an Oracle Linux 9.8 container (Podman), operated from a browser on Windows 11. With the dummy registered as an Azure BYOK provider, chat answered, and both the utility requests that generate progress messages and the main request reached the dummy |
| Interactive Copilot CLI with BYOK in the code-server terminal | Verified | In the terminal of the same code-server, with `COPILOT_PROVIDERS_CONFIG`, `COPILOT_OFFLINE=true`, and `NO_PROXY=127.0.0.1,localhost` set, interactive Copilot CLI 1.0.123 answered and its requests reached the dummy |
| Picking separate models with `chat.utilityModel` and `chat.utilitySmallModel` | Verified | Same environment. With a second BYOK model set in both settings, the utility requests reached that model's deployment and the main request reached the selected model's deployment |
| Traffic and answers with a real Azure OpenAI endpoint (Copilot CLI) | Verified | Copilot CLI 1.0.125 (Linux) in an Oracle Linux 9.8 container (Podman), through the client HTTP proxy (allowed host only `<resource>.openai.azure.com:443`), to a gpt-4.1-mini (2025-04-14) deployment on Azure OpenAI (eastus2, GlobalStandard). Checked a `-p` answer and tool use (file creation and `bash`) with Chat Completions (`apiVersion` 2024-10-21) and the Responses API (`apiVersion` 2025-03-01-preview), with no extra certificate setting. The Responses API returns 404 with `apiVersion` 2024-10-21. With a capacity of 10 (10,000 tokens per minute) the CLI keeps retrying on 429 and does not answer |

### Other CLIs

Table: Other CLIs verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Startup (`--version`) of agy 1.4.12, Claude Code 2.1.316, Codex 0.166.0, Grok 1.0.70 | Verified | Local Linux x86_64, both standalone and through local `backscratcher` PTY `job_start` (on a read-only file system Codex warns that it cannot create its PATH alias, without affecting version output) |
| Source verification (except Grok), target deployment, authentication, and inference of agy 1.5.26, Claude Code 2.1.332, Codex 0.174.0, and Grok 1.0.106 | Verified | An Oracle Linux 9.8 container attached only to an internal network with no route outside (Podman, reached through a jump container with `ProxyCommand` and `ssh -W`). The distributions, fetched locally (and, except Grok, checked against the hash of the source), were placed in `~/.local/share/backscratcher-coding-agents/<CLI>/<version>/`, their SHA-256 checked again on the target, and `--version` confirmed. Each signed in and answered through the client HTTP proxy of backscratcher v20261208.1.0 alone |

Sources, checks, authentication methods, and allowed destinations are as follows.  
The allowed destinations are those `proxy_status` recorded as allowed.

Table: Other CLIs sources and allowed destinations

| CLI | Source | Check | Authentication | Allowed destinations |
| --- | --- | --- | --- | --- |
| agy 1.5.26 | The URL in `linux_amd64.json` read by `https://antigravity.google/cli/install.sh` (`cli_linux_x64.tar.gz`) | Matches the SHA-512 in the manifest | Google sign-in in a browser | `oauth2.googleapis.com`, `www.googleapis.com`, `daily-cloudcode-pa.googleapis.com`, `aicode.googleapis.com`, `play.googleapis.com` |
| Claude Code 2.1.332 | `claude-code-releases/2.1.332/linux-x64/claude` (the version `stable` points to) | Matches the `linux-x64` SHA-256 in `manifest.json` at the same location | Pasting a URL and a code | Not recorded (beyond the number of events `proxy_status` keeps) |
| Codex 0.174.0 | `codex-package-x86_64-unknown-linux-musl.tar.gz` of `rust-v0.174.0` in GitHub `openai/codex` | Matches the GitHub digest | `codex login --device-auth` | `auth.openai.com`, `chatgpt.com`, `ab.chatgpt.com` |
| Grok 1.0.106 | `https://x.ai/cli/grok-1.0.106-linux-x86_64` (the version `https://x.ai/cli/stable` points to) | Not checked against the source, because no official hash is published | Device sign-in | `auth.x.ai`, `cli-chat-proxy.grok.com`, `grok.com`, `storage.googleapis.com` |

### Recording validation

After new validation, record in this document's verified scope the OS, CPU, and libc; CLI, code-server, and backscratcher versions; source and hash; authentication method (without secrets); allowed destinations; and verified stages with failure causes.

## Limitations

- Operations performed by a CLI coding agent inside the code-server terminal do not pass through `backscratcher` MCP tools, so `backscratcher` policy restrictions (`--allow-command`, `--allow-path`, etc.), redaction (`--redact`), confirmation (`--confirm`), and audit logging do not apply.
- Built-in tools that resolve DNS names directly on the target (such as Web Fetch) fail in closed networks unless combined with [remote-dns](remote-dns.md).
- When copying from Copilot CLI inside code-server shows `Copied` without updating the browser clipboard, use the [Command Palette method](#clipboard-copying-fails-only-inside-copilot-cli).
- In-editor Copilot Chat on Windows code-server does not trust private CAs via `NODE_EXTRA_CA_CERTS` or `SSL_CERT_FILE`; the CA must be registered in the local computer's `Root` certificate store.
- When an agent on a Windows target (such as Copilot Chat) fetches with a terminal command such as Windows PowerShell 5.1 `Invoke-WebRequest`, that traffic does not go through the HTTP proxy through the client ([limitations of the HTTP proxy through the client](client-proxy.md#limitations)).
- Grok publishes no official hash, so its distribution cannot be checked against the source.
