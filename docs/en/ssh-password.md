# Storing SSH passwords (ssh-pass)

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/ssh-password.md](../ja/ssh-password.md)) is the single source of truth (SSOT) and takes precedence if they differ.

This document explains how to connect to password-authenticated SSH servers (jump servers and targets) without typing the password.  
Store a password per `USER@HOST` with `backscratcher ssh-pass`, and `backscratcher` hands it to `ssh` through OpenSSH's standard `SSH_ASKPASS` mechanism.  
There are three ways in, and they work the same on Linux, macOS, and Windows:

- the `ssh` started by `backscratcher bridge` (MCP agents) and `backscratcher session start`
- `backscratcher ssh` and `backscratcher scp` (wrappers used in place of `ssh` and `scp`; scripts and the `backscratcher-connect` skill)
- `backscratcher` placed as `ssh` and `scp` in a directory of their own (`remote.SSH.path` of VS Code Remote - SSH)

The route (`ProxyJump`, `ProxyCommand`, user name, port) is written in the client's `~/.ssh/config`, as for any other use.

## Use cases

- Using jump servers or targets where public key authentication is not available (or not allowed) from an MCP agent or VS Code.
- Connecting to password-authenticated servers behind an authenticated HTTP proxy ([SSH route proxy](ssh-proxy.md)). The proxy password is stored with `--password-file` and the SSH passwords with `ssh-pass`.
- Entering only the first hop with a password, and the second hop with a key or hostbased authentication on the first hop (the client takes no part in the authentication between the first and second hops).

## Two layouts

Table: Two multi-hop SSH layouts

| Layout | How the route is written | Hops the client authenticates to | Passwords to store |
| --- | --- | --- | --- |
| A: every hop uses password authentication | `ProxyJump hop1` in the second hop's Host block | First and second | `USER@HOST` of the first and second hops |
| B: the second hop uses a key or hostbased authentication on the first hop | Nested `ssh hop1 ssh target` | First only | `USER@HOST` of the first hop |

```mermaid
flowchart LR
    C["Client<br/>ssh (stored passwords)"] -->|"CONNECT (Basic auth)"| P["SSH route proxy"]
    P --> H1["hop1<br/>password authentication"]
    H1 -->|"A: ProxyJump (client authenticates)"| T2["target2<br/>password authentication"]
    H1 -->|"B: ssh on hop1 (hop1's key)"| T3["target3<br/>public key / hostbased"]
```

Figure: Two password authentication layouts for multi-hop SSH

- **A**: The SSH connection to the second hop runs from the client through a forward on the first hop. The second hop's password is sent inside the encrypted SSH connection, so the first hop cannot read it. The first hop's sshd must allow port forwarding (`AllowTcpForwarding`).
- **B**: The second hop's `ssh` runs on the first hop and enters the second hop with the first hop's key (`~/.ssh/id_*`) or hostbased authentication. Passwords stored on the client are not used for the second hop. It works even when the first hop's sshd does not allow port forwarding.

## Prerequisites

- The client's OpenSSH is 8.5 or later (including Windows OpenSSH and the OpenSSH of Git for Windows). Earlier versions are disabled by default (see [OpenSSH before 8.5](#openssh-before-85)).
- Register the host key of every hop that the agent uses in `known_hosts` beforehand. The `ssh` started by the agent cannot answer host key confirmations, so connections to unregistered hosts fail.

## Procedure

### Writing the route

Write the route in the client's `~/.ssh/config`.  
The following example goes from hop1 (password authentication) behind an SSH route proxy to target2 (layout A) and target3 (layout B).

```text
Host hop1
    HostName hop1.example.com
    User alice
    ProxyCommand /home/alice/.local/bin/backscratcher connect -H alice@proxy.example.com:8080 --password-file /home/alice/.ssh/proxy.pass %h %p
    ServerAliveInterval 30

Host target2
    HostName target2.internal
    User bob
    ProxyJump hop1
    ServerAliveInterval 30
```

- target3 of layout B is not written in the client's `~/.ssh/config`. On hop1, prepare the hop1 user's key (such as `~/.ssh/id_ed25519`) and, if needed, `~/.ssh/config` (`User` and so on), and check that `ssh target3` succeeds there without interaction.
- On Windows clients, use `/` as the path separator (for example `C:/Users/alice/bin/backscratcher.exe`).
- Keep `NumberOfPasswordPrompts` at its default (3). A rejected stored password is detected by the second prompt from `ssh` (see [Behavior](#behavior)). With 1, it cannot be detected and the wrong password is sent on every connection.
- If you specify `PreferredAuthentications`, include the methods the servers use (`password`, `keyboard-interactive`).

### Registering host keys

Connect to every hop once in a terminal, check the host keys, and register them. Type the passwords by hand this one time.

```text
ssh hop1 true
ssh target2 true
```

### Storing the passwords

For each hop, store the password under the `USER@HOST` that `ssh` shows when it asks for the password.  
`HOST` is the host name after `HostName` in `~/.ssh/config` is applied, or the `HostKeyAlias` value when one is set.  
Host names are not case-sensitive.  
The input is not echoed.

```text
backscratcher ssh-pass set alice@hop1.example.com
backscratcher ssh-pass set bob@target2.internal
```

Without a terminal, the password can be read from the first line of standard input (`--stdin`).  
Pass it in a way that leaves it in neither the command line nor the history.

### Checking the connection

`backscratcher ssh` passes its arguments to `ssh` unchanged.

```text
backscratcher ssh target2 id -un
backscratcher ssh -T hop1 ssh -T target3 id -un
```

### Registering with the agent

The `ssh` started by `bridge` receives the stored passwords.  
Do not give `BatchMode=yes` to the `ssh` that runs on the client (it disables password authentication).  
An `ssh` that uses stored passwords never waits for terminal input, so it exits at once when authentication fails.

```bash
# Layout A
claude mcp add backscratcher-target2 -- /home/alice/.local/bin/backscratcher bridge -- ssh -T target2 /tmp/backscratcher-1000/backscratcher --mcp
# Layout B (give BatchMode=yes to the ssh on hop1)
claude mcp add backscratcher-target3 -- /home/alice/.local/bin/backscratcher bridge -- ssh -T hop1 ssh -T -o BatchMode=yes target3 /tmp/backscratcher-1000/backscratcher --mcp
```

When deploying with the `backscratcher-connect` skill, set the environment variable `BACKSCRATCHER_SSH` to `backscratcher ssh`.  
The route (`ROUTE`) is `target2` for layout A (the hops are left to `ProxyJump`) and `hop1,target3` for layout B.

```bash
export BACKSCRATCHER_SSH="/home/alice/.local/bin/backscratcher ssh"
"$SKILL"/scripts/deploy.sh target2 linux-amd64
"$SKILL"/scripts/deploy.sh hop1,target3 linux-amd64
```

### VS Code Remote - SSH

1. Create a directory of its own and place `backscratcher` in it as `ssh` and `scp` (VS Code copies the server with the `scp` in the same directory as `remote.SSH.path`). Do not add this directory to `PATH`. Recreate hard links and copies after updating `backscratcher`.

    On Linux and macOS, run the following commands.

    ```bash
    mkdir -p ~/.local/share/backscratcher/vscode-ssh
    ln -s ~/.local/bin/backscratcher ~/.local/share/backscratcher/vscode-ssh/ssh
    ln -s ~/.local/bin/backscratcher ~/.local/share/backscratcher/vscode-ssh/scp
    ```

    On Windows, run the following commands.

    ```powershell
    # Windows (PowerShell). Hard links must be on the same drive
    New-Item -ItemType Directory C:\Users\alice\bin\vscode-ssh
    New-Item -ItemType HardLink -Path C:\Users\alice\bin\vscode-ssh\ssh.exe -Target C:\Users\alice\bin\backscratcher.exe
    New-Item -ItemType HardLink -Path C:\Users\alice\bin\vscode-ssh\scp.exe -Target C:\Users\alice\bin\backscratcher.exe
    ```

    These `ssh` and `scp` run the real `ssh` and `scp` in `PATH` ([Finding the real ssh and scp](#finding-the-real-ssh-and-scp)). To use other versions, set the environment variables `BACKSCRATCHER_SSH_PATH` and `BACKSCRATCHER_SCP_PATH`.

2. In the VS Code settings, set `remote.SSH.path` to the absolute path of `ssh` in that directory. Also set `remote.SSH.remotePlatform` so that VS Code does not ask for the target's OS.

    ```json
    "remote.SSH.path": "C:\\Users\\alice\\bin\\vscode-ssh\\ssh.exe",
    "remote.SSH.remotePlatform": { "target2": "linux" }
    ```

    When setting `remote.SSH.configFile` on Windows, use `/` as the separator (for example `C:/Users/alice/.ssh/config`). Git for Windows `ssh` starts the second `ssh` of `ProxyJump` through `sh`, which drops `\`.

3. Connect to `target2` with "Remote-SSH: Connect to Host...". Stored passwords are supplied automatically; passwords of `USER@HOST` that are not stored, rejected passwords, and host key confirmations are asked in VS Code's input box.

VS Code Remote - SSH cannot connect to target3 of layout B directly (VS Code's `ssh` runs on the client and cannot use hop1's key).  
Use the layout of [Using a target from VS Code Remote - SSH](vscode-remote-ssh.md) (port forwarding over the agent's MCP connection).  
There VS Code connects with a dedicated key, and only `bridge` uses the passwords.

## Subcommands and environment variables

Table: Subcommands

| Command | Action |
| --- | --- |
| `backscratcher ssh-pass set [--stdin] USER@HOST` | Reads the password from the terminal (no echo) or from the first line of standard input and stores it, replacing any earlier one and its rejection record |
| `backscratcher ssh-pass delete USER@HOST` | Deletes the stored password |
| `backscratcher ssh-pass list` | Lists the `USER@HOST` that have a stored password (not the passwords), marking rejected ones with `rejected` |
| `backscratcher ssh-pass dir` | Shows the directory that holds the passwords |
| `backscratcher ssh [SSH ARGS...]` | Runs `ssh` set up to use the stored passwords; the exit code is that of `ssh` |
| `backscratcher scp [SCP ARGS...]` | Runs `scp` with the same setup (the `ssh` that `scp` starts also gets the passwords) |
| `ssh`, `scp` (links or copies of `backscratcher`) | Same as `backscratcher ssh` and `backscratcher scp` |

Table: Environment variables

| Environment variable | Contents |
| --- | --- |
| `BACKSCRATCHER_SSH_PASSWORD_DIR` | Directory that holds the passwords. The default is `backscratcher/ssh-passwords` in the user's configuration directory (`$XDG_CONFIG_HOME` or `~/.config` on Linux and macOS, `%AppData%` on Windows) |
| `BACKSCRATCHER_SSH_PATH`, `BACKSCRATCHER_SCP_PATH` | The `ssh` and `scp` that `backscratcher ssh` and `backscratcher scp` run. The default is the one in `PATH` (excluding the wrapper itself) |
| `BACKSCRATCHER_SSH_ASKPASS_LEGACY` | `1` enables it for OpenSSH before 8.5 too ([OpenSSH before 8.5](#openssh-before-85)) |
| `BACKSCRATCHER_SSH` | Command that the `backscratcher-connect` skill's scripts use for the first hop (default `ssh`) |

`backscratcher` sets `SSH_ASKPASS`, `SSH_ASKPASS_REQUIRE`, `BACKSCRATCHER_SSH_ASKPASS`, and `BACKSCRATCHER_SSH_ASKPASS_NEXT` in the environment of `ssh`.  
Users do not need to set them.

## Behavior

### Environment

`bridge`, `session start`, `backscratcher ssh`, and `backscratcher scp` check the version with `ssh -V` and, for 8.5 or later, set `SSH_ASKPASS` (`backscratcher` itself) and `SSH_ASKPASS_REQUIRE=force`.  
`bridge` checks the `ssh` given as `COMMAND` when it is `ssh`, and the `ssh` in `PATH` when it is a script or other program.

An `SSH_ASKPASS` that is already set (by VS Code, for example) is kept as the next helper.  
The `ssh` that `ssh` starts for `ProxyJump` inherits the same environment.

### Finding the real ssh and scp

`backscratcher ssh`, `backscratcher scp`, and a `backscratcher` placed under the name `ssh` or `scp` by default run the `ssh` or `scp` in `PATH` that is not `backscratcher` itself.  
A file is taken to be `backscratcher` itself when it is the same file (a link) or when its content carries the `backscratcher` identifier (a copy).

If `backscratcher` wrappers still start each other three times in a row (for example a script named `ssh` that runs `backscratcher`), the environment variable `BACKSCRATCHER_WRAPPER_DEPTH` detects it and the command fails.

### Answering prompts

When `ssh` calls `backscratcher` (the helper), it returns a stored password only for prompts of these two forms:

- `USER@HOST's password:` (password authentication; the text is made by `ssh`)
- `(USER@HOST) Password:` (keyboard-interactive authentication whose server prompt is `Password:`, PAM's default prompt. `ssh` 8.5 and later add `(USER@HOST)`, so the server cannot claim another `USER@HOST`)

Prompts for a `USER@HOST` that is not stored, host key confirmations, key passphrases, one-time passwords and so on are not answered and go to the next helper (such as VS Code's input box).

Without a next helper, when standard error is a terminal, they are asked on the terminal as `ssh` itself would (passwords without echo, `(yes/no` confirmations with echo).  
Running in a local terminal, and VS Code Remote - SSH reading the terminal output (the default on Windows), can answer them.

With neither (for example an `ssh` started by an agent, whose standard error is a pipe), `ssh` authentication fails without waiting for input.

### Checking the caller

Before a stored password is returned, the direct parent of the helper must be `ssh`.

The full executable path is read from `/proc/<pid>/exe` on Linux, from `sysctl` `kern.procargs2` on macOS, and from `QueryFullProcessImageName` on Windows.  
The file name must be `ssh` (`ssh.exe` on Windows, compared without regard to case), and the file must not be the same file as this `backscratcher` executable.  
A wrapper that is this `backscratcher` placed under the name `ssh` fails this check when it calls the helper directly.

When the check fails, the stored password is not returned, and standard error shows `backscratcher askpass: the caller is not ssh (REASON), so the stored password is not sent` (`REASON` is that the executable could not be read, `caller is <path>`, `caller is backscratcher itself`, and so on).  
The prompt is then passed to the next helper (`BACKSCRATCHER_SSH_ASKPASS_NEXT`) or, when standard error is a terminal, asked on the terminal. With neither, it fails.  
The record of having given the password and the record of rejection are left unchanged, and the calling process is not terminated.

On operating systems other than Linux, macOS, and Windows the executable path cannot be read (`executable path is not available on this OS`), so a stored password is never returned.

### Detecting rejection

A stored password is given only once per `ssh` process, and having given it is recorded in a state file in the storage directory.  
When the same `ssh` asks for the same `USER@HOST` again, the server is taken to have rejected the password, and the rejection is recorded.  
A password recorded as rejected is not given to any connection until it is replaced with `ssh-pass set`; the prompt is asked through the next helper or on the terminal.

With neither a next helper nor a terminal, `ssh` would go on trying with an empty password even without an answer, and the server also counts that as a failure.  
To prevent this, `backscratcher` terminates that `ssh`.  
The exit code of `ssh` is then 143 (SIGTERM) on Linux and macOS and 255 on Windows.  
So a wrong password causes only one failure on the server, and repeated reconnections by the agent do not lock the account.

When having given the password cannot be recorded, for example because the storage directory is not writable, the password is not given and the cause is written to standard error.  
The prompt is then handled as after a rejection: it is asked through the next helper or on the terminal, and with neither, that `ssh` is terminated.

### Storage and protection

Passwords are stored in one file per `USER@HOST`.

- **Creation and format**: A missing directory is created for the user alone (mode `0700` on Linux and macOS, a protected DACL that allows only the user on Windows). On Linux and macOS, the file is created with mode `0600` and the password is stored as one line. On Windows, the file gets a protected DACL that allows only the user, and the password is encrypted with DPAPI (the user's credentials).
- **Check when reading**: The directory and the file must belong to the user and grant nobody else access, and the file must be a regular file (not a link). The conditions differ by OS as follows.
    - On Linux and macOS, the group and other users must have no permission (for example `0700` for the directory and `0600` for the file).
    - On Windows, the owner must be the user or Administrators, and the DACL must allow only the user, SYSTEM, Administrators and the creator owner.
- **When the conditions are not met**: An error is reported and the password is not used (on Linux and macOS, when the permissions are the cause, the error names `chmod`). The conditions for the file are the same as for the [password file of the route proxy](ssh-proxy.md#permission-check-of-the-password-file); `ssh-pass` also checks the storage directory. An existing directory with wide permissions is not accepted when storing either.
- **Level of protection**: On Linux and macOS the password is stored unencrypted, so the protection equals that of a private key without a passphrase. On Windows, programs running as the same user can decrypt it, but the file alone, taken from a disk or a backup, cannot be decrypted.

## OpenSSH before 8.5

`ssh` before OpenSSH 8.5 shows keyboard-interactive prompts exactly as the server sent them (the `(USER@HOST)` prefix was added in 8.5; 8.4 honors `SSH_ASKPASS_REQUIRE` but adds no prefix).  
A malicious server could therefore send the prompt `alice@hop1's password:` and obtain the password stored for another host (hop1).  
For this reason it is disabled by default for `ssh` before 8.5.

Setting the environment variable `BACKSCRATCHER_SSH_ASKPASS_LEGACY=1` enables it before 8.5 too.  
Then meet all of the following:

- Write `PreferredAuthentications publickey,password` in a `Host *` block at the end of `~/.ssh/config`, so that keyboard-interactive authentication is not used. With OpenSSH 8.0p1, keyboard-interactive authentication is performed even with `KbdInteractiveAuthentication no` and `ChallengeResponseAuthentication no`.
- Start `ssh` from a process without a terminal. `ssh` before 8.4 reads from the terminal when it can open one. `bridge` then starts `ssh` in a new session (without a terminal). `backscratcher ssh` does not detach the terminal, so run it from a process without a terminal.

In this case, `backscratcher` answers only prompts of the form `USER@HOST's password:`. It cannot be used with keyboard-interactive servers.  
When `DISPLAY` is unset, `backscratcher` also sets it in the environment of `ssh`.

## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Storing, reading, deleting and listing, key normalization, prompt matching (including rejection of forged prompts), detecting and recording rejection, passing prompts to the next helper, version checks, building the environment | Verified | Automated tests on Linux (go1.26.0) and Windows 11 Pro for Workstations (build 26300, amd64). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) |
| Layouts A and B, use with an SSH route proxy, the `backscratcher-connect` skill scripts (`remote.sh`, `detect.sh`, `deploy.sh`, `probe.sh`), MCP operations over `bridge` (`exec_run`), rejection detection (one failure on the server, not sent on reconnection, success after `set`), symbolic links `ssh` and `scp` (including with their directory first in `PATH`) | Verified | Client in an Oracle Linux 10.2 container (OpenSSH 9.9p1). Squid 6.10 (Basic authentication), hop1 (password authentication), target2 (keyboard-interactive, PAM), and target3 (hop1's key only) in Oracle Linux 10.2 containers with OpenSSH 9.9p1 (Podman 4.9.4, WSL2) |
| Same as above (except VS Code), storage with DPAPI, passing prompts to a next helper (`.cmd`), hard links `ssh.exe` and `scp.exe` (`scp` of both Windows OpenSSH and Git for Windows), no real `ssh.exe` left after the wrapper is killed | Verified | Windows OpenSSH 9.5p2 and Git for Windows OpenSSH 10.6p1 on Windows 11 Pro for Workstations (build 26300). Servers are the containers above |
| Windows: refusing a store folder and a stored password file owned by another account | Verified | Automated tests (`internal/ownerdir`). They need the right to set an owner (`SeRestorePrivilege`) and are skipped without it. CI (GitHub Actions `windows-latest`, Windows Server 2025) and an elevated administrator session on a Windows 11 (build 26300.9974, amd64) virtual machine |
| Stored passwords are not given to forged prompts (a test server sending `alice@hop1's password:` and `(alice@hop1) Password:` as keyboard-interactive prompts) | Verified | OpenSSH 9.9p1 (Linux), Windows OpenSSH 9.5p2, Git for Windows OpenSSH 10.6p1 |
| OpenSSH before 8.5: disabled by default, password authentication and layout B with `BACKSCRATCHER_SSH_ASKPASS_LEGACY=1`, forged prompts not answered with `PreferredAuthentications publickey,password` | Verified | OpenSSH 8.0p1 on Oracle Linux 8.10 (WSL2) |
| Treating OpenSSH 8.4 as before 8.5 (version check) | Verified | Automated test of the version check (the output of `OpenSSH_8.4p1`) |
| Default disabled behavior and `BACKSCRATCHER_SSH_ASKPASS_LEGACY=1` on OpenSSH 8.4, not answering forged prompts (a test server that offers keyboard-interactive authentication first) with `PreferredAuthentications publickey,password`, and answering them without it | Verified | Debian 11 in a podman container (OpenSSH 8.4p1, WSL2, amd64) |
| VS Code Remote - SSH: connecting with `ssh.exe` and `scp.exe` in a directory of their own (including copying the server to an offline target with `scp`), entering passwords that are not stored or were rejected in the input box, no processes left after closing the window. Both the terminal mode (default) and `remote.SSH.useLocalServer: true` | Verified | VS Code 1.145.3 (ZIP), Remote-SSH 0.128.0, Windows 11 Pro for Workstations (build 26300). `ssh` is Git for Windows OpenSSH 10.6p1. With Windows OpenSSH 9.5p2, connecting and entering a password in the input box (not copying the server) |
| Connections from macOS clients (other than automated tests) | Unverified | None |
| A stored password is returned only when the caller's executable is named `ssh` (`ssh.exe` on Windows, compared without regard to case) and is not this `backscratcher`. A different name, this program itself, or an executable that cannot be read does not return it; the prompt goes to the next helper or the terminal, and the record of having given the password and the record of rejection are left unchanged | Verified | Automated tests (`internal/sshpass`). Linux. The CI matrix is the storing and reading row |
| Reading the caller's executable path (`/proc/<pid>/exe` on Linux, `kern.procargs2` on macOS, `QueryFullProcessImageName` on Windows). The running process's own path is read, and the check refuses it because that process is not `ssh` | Verified | Automated tests (`internal/sshpass`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) |
| A stored password is not returned on an operating system other than Linux, macOS, and Windows | Unverified | None (the CI operating systems are Linux, macOS, and Windows) |

## Limitations

- With nested `ssh hop1 ssh target`, the second `ssh` runs on the jump server, so passwords stored on the client cannot be used for the second hop. When the second hop also uses password authentication, use `ProxyJump` (layout A).
- Passwords are matched by user name and host name only; port numbers are not distinguished. To tell apart different hosts with the same name, give them different names with `HostKeyAlias`.
- Key passphrases, keyboard-interactive prompts other than `Password:` (such as one-time passwords), and password change requests are not supported.
- In configurations where one `ssh` process asks for the password of the same `USER@HOST` twice (such as `AuthenticationMethods password,keyboard-interactive`), the second request is taken as a rejection.
- OS credential stores on Linux and macOS (Secret Service, Keychain) are not supported.
- A process of the same user can start a real `ssh` against a server it controls (`ProxyCommand`, for example) and receive the password on that server. The caller check stops a program other than `ssh` from taking the password directly from the helper.
- A file that is named `ssh` and is not `backscratcher` passes the name check.
- On operating systems other than Linux, macOS, and Windows, a stored password is not returned.
