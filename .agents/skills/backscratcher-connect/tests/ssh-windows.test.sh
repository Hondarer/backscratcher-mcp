#!/bin/sh
# End-to-end test over SSH to the OpenSSH server of this Windows machine (127.0.0.1), run from Git for
# Windows bash. For each default shell of sshd in turn (DefaultShell unset = cmd, Windows PowerShell 5.1,
# PowerShell 7, Git for Windows bash), the script sets HKLM\SOFTWARE\OpenSSH DefaultShell, restarts sshd,
# checks that the login shell is that shell, and then runs the skill's detect.sh, deploy.sh, status.sh and
# probe.sh over the route (probe.sh also with an --allow-path value that has a space, a double quote, a
# single quote, a dollar sign and a backslash, which probe.sh passes with --args-b64 made by the same
# binary as the local backscratcher, written the same way for every shell). A backscratcher session start (the bridge relay) then calls sys_get_info,
# exec_run, fs_write, fs_read, env_init and forward_open (a local forward to a listener on this machine,
# which is also the target). uninstall.sh removes the binary again, so every shell deploys it anew.
# The nested route HOST,HOST goes through the sshd of this machine twice, so the default shell under test
# is both the jump host's shell (which evaluates the second ssh command that remote.sh builds) and the
# target's shell. probe.sh runs over it plainly and with the same --allow-path value; the second hop uses
# the ssh found by that shell and a configuration, key and known_hosts in the temporary directory, named
# by Windows paths that both the Git for Windows ssh and the Windows OpenSSH client read.
# At the end the original DefaultShell is restored, and a summary prints the result of each shell, for
# the direct route and the nested route.
#
# Requirements: sshd is installed and running, the test key is authorized for this user
# (administrators_authorized_keys for an administrator), and the script runs elevated (it changes the
# registry and restarts sshd). The same binary is the client and the deployed target binary. The ssh
# configuration and known_hosts are created in a temporary directory and passed with ssh -F, so the
# user's ~/.ssh is neither read nor changed.
# Usage: ssh-windows.test.sh BACKSCRATCHER_EXE IDENTITY_FILE
# Environment:
#   BACKSCRATCHER_TEST_SHELLS  shells to test, in order (default: cmd powershell pwsh bash)
#   BACKSCRATCHER_TEST_PORT    port of sshd (default 22)
set -eu

usage() {
	echo "usage: ssh-windows.test.sh BACKSCRATCHER_EXE IDENTITY_FILE" >&2
	exit 2
}

[ $# -eq 2 ] || usage
case $(uname -s) in
MINGW* | MSYS*) ;;
*)
	echo "run this from Git for Windows bash; got $(uname -s)" >&2
	exit 1
	;;
esac
case $(uname -m) in
x86_64) goarch=amd64 ;;
aarch64) goarch=arm64 ;;
*)
	echo "unsupported architecture: $(uname -m)" >&2
	exit 1
	;;
esac
for c in cygpath ssh ssh-keygen curl iconv base64 powershell; do
	if ! command -v "$c" >/dev/null 2>&1; then
		echo "$c is not on PATH" >&2
		exit 1
	fi
done
client=$(cygpath -u "$1")
key=$(cygpath -u "$2")
if [ ! -f "$client" ]; then
	echo "no such file: $1" >&2
	exit 1
fi
if [ ! -f "$key" ]; then
	echo "no such file: $2" >&2
	exit 1
fi
client=$(cd "$(dirname "$client")" && pwd)/$(basename "$client")
key=$(cd "$(dirname "$key")" && pwd)/$(basename "$key")
skill=$(cd "$(dirname "$0")/.." && pwd)
# shellcheck source=../scripts/ps.sh
. "$skill/scripts/ps.sh"
py=
for c in python3 python; do
	if command -v "$c" >/dev/null 2>&1 && "$c" -c 'import sys' >/dev/null 2>&1; then
		py=$c
		break
	fi
done
[ -n "$py" ] || {
	echo "python3 or python is not on PATH" >&2
	exit 1
}
shells=${BACKSCRATCHER_TEST_SHELLS:-cmd powershell pwsh bash}
port=${BACKSCRATCHER_TEST_PORT:-22}
user=${USERNAME:?USERNAME is not set}

# Paths given to native programs (backscratcher, python, the Windows registry) are converted with cygpath
# here, so Git for Windows must not convert arguments on its own.
MSYS_NO_PATHCONV=1
MSYS2_ARG_CONV_EXCL='*'
export MSYS_NO_PATHCONV MSYS2_ARG_CONV_EXCL

host_alias=bs-ssh-windows
# No spaces in the path: BACKSCRATCHER_SSH_OPTS is split into words.
T=$(mktemp -d /tmp/bs-ssh-windows.XXXXXX)
Tm=$(cygpath -m "$T")
# backscratcher creates the directory, restricted to this user.
BACKSCRATCHER_SESSION_DIR=$Tm/sessions
export BACKSCRATCHER_SESSION_DIR
out=$T/out
err=$T/err
listener=
original_shell=
original_saved=

# run_ps SCRIPT runs a PowerShell script on this machine (Windows PowerShell 5.1) and prints its output.
run_ps() {
	_c=$(ps_encode "$1") || return 1
	# The command line holds several words (no quotes, $ or %).
	# shellcheck disable=SC2086
	if $_c </dev/null >"$T/ps.out" 2>&1; then _rc=0; else _rc=$?; fi
	tr -d '\r' <"$T/ps.out"
	return "$_rc"
}

# set_default_shell VALUE sets DefaultShell (removes it when VALUE is empty), restarts sshd and prints
# the values sshd reads.
# The single-quoted text is PowerShell: $ must reach it unexpanded.
# shellcheck disable=SC2016
set_default_shell() {
	case $1 in *"'"*)
		echo "a DefaultShell value must not contain a single quote: $1" >&2
		return 1
		;;
	esac
	if [ -z "$1" ]; then
		_set='Remove-ItemProperty -Path $k -Name DefaultShell -ErrorAction SilentlyContinue'
	else
		_set="New-ItemProperty -Path \$k -Name DefaultShell -PropertyType String -Value '$1' -Force | Out-Null"
	fi
	run_ps '$ErrorActionPreference = "Stop"
$k = "HKLM:\SOFTWARE\OpenSSH"
if (-not (Test-Path $k)) { New-Item -Path $k | Out-Null }
'"$_set"'
Restart-Service sshd
$p = Get-ItemProperty -Path $k
"DefaultShell=" + $p.DefaultShell
"DefaultShellCommandOption=" + $p.DefaultShellCommandOption
"sshd=" + (Get-Service sshd).Status'
}

cleanup() {
	if [ -n "$listener" ]; then
		kill "$listener" 2>/dev/null || true
	fi
	if [ -n "$original_saved" ]; then
		echo "restoring DefaultShell=${original_shell:-(unset)}"
		set_default_shell "$original_shell" || echo "WARNING: could not restore DefaultShell" >&2
	fi
	rm -rf "$T"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

# The versions that the documents cite: Windows, the OpenSSH server, the shells and the client tools.
# The single-quoted text is PowerShell: $ must reach it unexpanded.
# shellcheck disable=SC2016
if ! run_ps '$ErrorActionPreference = "Stop"
$o = Get-CimInstance Win32_OperatingSystem
$cv = Get-ItemProperty "HKLM:\SOFTWARE\Microsoft\Windows NT\CurrentVersion"
"os: " + $o.Caption + " " + $o.Version + "." + $cv.UBR + " (" + $cv.DisplayVersion + ", " + $env:PROCESSOR_ARCHITECTURE + ")"
$s = Get-CimInstance Win32_Service | Where-Object Name -eq "sshd"
if (-not $s) { throw "the sshd service is not installed" }
$exe = $s.PathName.Trim([char]34)
"sshd: " + $exe + " (file version " + (Get-Item $exe).VersionInfo.FileVersion + ", " + $s.State + ")"
"sshd-dir=" + (Split-Path $exe)
$p = Get-ItemProperty -Path HKLM:\SOFTWARE\OpenSSH -ErrorAction SilentlyContinue
"DefaultShell=" + $p.DefaultShell' >"$out" 2>"$err"; then
	echo "FAIL: reading the Windows and sshd versions" >&2
	cat "$out" >&2
	exit 1
fi
grep -v -e '^sshd-dir=' -e '^DefaultShell=' "$out"
sshd_dir=$(sed -n 's/^sshd-dir=//p' "$out")
original_shell=$(sed -n 's/^DefaultShell=//p' "$out")
original_saved=1
[ -z "$sshd_dir" ] || [ ! -x "$(cygpath -u "$sshd_dir")/ssh.exe" ] ||
	"$(cygpath -u "$sshd_dir")/ssh.exe" -V 2>&1 | sed 's/^/OpenSSH (package of sshd): /'
echo "DefaultShell before the test: ${original_shell:-(unset)}"
echo "client: $("$client" --version | head -n 1)"
ssh -V 2>&1 | sed 's/^/ssh client: /'
echo "git: $(git --version 2>/dev/null || echo unknown), bash $BASH_VERSION"
echo "python: $("$py" --version 2>&1)"

# The DefaultShell values: Windows PowerShell 5.1, PowerShell 7 (pwsh on PATH) and Git for Windows bash
# (bin\bash.exe, which sets up PATH for the Git tools).
powershell_exe=$(cygpath -w -S)\\WindowsPowerShell\\v1.0\\powershell.exe
pwsh_exe=
if command -v pwsh >/dev/null 2>&1; then
	pwsh_exe=$(cygpath -w "$(command -v pwsh)")
	# bash may name the program without its extension.
	case $pwsh_exe in
	*.exe) ;;
	*) pwsh_exe=$pwsh_exe.exe ;;
	esac
fi
git_root=$(cygpath -w /)
bash_exe=${git_root%\\}\\bin\\bash.exe

# The known host key is read from the sshd configuration directory (the server runs on this machine).
programdata=$(cygpath -u "${PROGRAMDATA:-C:\\ProgramData}")
if [ -r "$programdata/ssh/ssh_host_ed25519_key.pub" ]; then
	hostkey=$(cut -d' ' -f1,2 "$programdata/ssh/ssh_host_ed25519_key.pub" | tr -d '\r')
else
	echo "FAIL: cannot read $programdata/ssh/ssh_host_ed25519_key.pub" >&2
	exit 1
fi
printf '%s %s\n' "$host_alias" "$hostkey" >"$T/known_hosts"
cat >"$T/ssh_config" <<EOF
Host $host_alias
	HostName 127.0.0.1
	Port $port
	User $user
	IdentityFile "$(cygpath -m "$key")"
	IdentitiesOnly yes
	IdentityAgent none
	HostKeyAlias $host_alias
	UserKnownHostsFile "$Tm/known_hosts"
	GlobalKnownHostsFile /dev/null
	StrictHostKeyChecking yes
	BatchMode yes
	ConnectTimeout 10
EOF
BACKSCRATCHER_SSH_OPTS="-F $T/ssh_config -o BatchMode=yes"
export BACKSCRATCHER_SSH_OPTS

# The configuration of the nested route. remote.sh passes the same options to the ssh of the jump host
# (this machine, in the login shell under test), which may be the Windows OpenSSH client: the path of -F is
# a Windows path, and the key is a copy that only this user can read (that client refuses a private key
# that other users may read). The copy lives in the temporary directory, not in the user's ~/.ssh.
cp "$key" "$T/id_nested"
if ! icacls.exe "$(cygpath -w "$T/id_nested")" /inheritance:r /grant:r "$user:F" >"$out" 2>&1; then
	echo "FAIL: cannot restrict the access to the copy of the test key" >&2
	cat "$out" >&2
	exit 1
fi
sed "s|^\tIdentityFile .*|\tIdentityFile \"$Tm/id_nested\"|" "$T/ssh_config" >"$T/ssh_config_nested"
grep -q -F "IdentityFile \"$Tm/id_nested\"" "$T/ssh_config_nested" || {
	echo "FAIL: cannot write the configuration of the nested route" >&2
	exit 1
}
nested_opts="-F $Tm/ssh_config_nested -o BatchMode=yes"
nested_route=$host_alias,$host_alias
# backscratcher (a native program) starts this ssh for the session.
ssh_exe=$(cygpath -w "$(command -v ssh)")

# A copy of the skill with bin/ holding the binary, as make dist would leave it.
mkdir "$T/skill" "$T/skill/bin"
cp -R "$skill/scripts" "$T/skill/"
cp "$client" "$T/skill/bin/backscratcher-windows-$goarch.exe"
version=$("$client" --version | tr -d '\r' | sed -n 's/^backscratcher //p' | head -n 1)
echo "$version" >"$T/skill/bin/VERSION"
scripts=$T/skill/scripts

# A local HTTP server that appends each request path to a log file. The target is this machine, so a
# local forward from the session reaches it at 127.0.0.1.
cat >"$T/listener.py" <<'EOF'
import http.server, os, sys

class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        with open(sys.argv[2], "a") as log:
            log.write(self.path + "\n")
        body = b"bs-ssh-windows-ok\n"
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass

server = http.server.HTTPServer(("127.0.0.1", int(sys.argv[1])), Handler)
with open(sys.argv[3] + ".tmp", "w") as f:
    f.write(str(server.server_address[1]))
os.rename(sys.argv[3] + ".tmp", sys.argv[3])
server.serve_forever()
EOF
: >"$T/fwd.log"
"$py" "$Tm/listener.py" 0 "$Tm/fwd.log" "$Tm/fwd.port" >"$T/listener.out" 2>&1 &
listener=$!
i=0
until [ -s "$T/fwd.port" ]; do
	i=$((i + 1))
	if [ "$i" -ge 100 ]; then
		echo "FAIL: the local HTTP server did not start" >&2
		cat "$T/listener.out" >&2
		exit 1
	fi
	sleep 0.1
done
cport=$(cat "$T/fwd.port")

# The option value of ssh-e2e.test.sh. Windows makes the rooted path absolute on the current drive and
# uses backslashes, so sys_get_info must report <drive>:\tmp\e2e probe "q" it's $HOME \x.
# shellcheck disable=SC2016 # the dollar sign must stay literal
odd='/tmp/e2e probe "q" it'\''s $HOME \x'
printf '%s' "$odd" >"$T/odd.txt"
cat >"$T/odd.py" <<'EOF'
import json, re, sys
want = open(sys.argv[1], encoding="utf-8").read().replace("/", "\\")
r = json.loads(sys.stdin.readline())
c = r["result"]
info = c.get("structuredContent") or json.loads(c["content"][0]["text"])
prefix = "Writable paths: "
got = [x[len(prefix):] for x in info.get("restrictions", []) if x.startswith(prefix)]
print("expected <drive>:" + want)
print("received " + (" | ".join(got) if got else "(no Writable paths)"))
sys.exit(0 if any(re.fullmatch("[A-Za-z]:" + re.escape(want), g) for g in got) else 1)
EOF

# The per-shell run. It runs in a subshell, so fail ends only the current shell's run.
label=
current=
fail() {
	echo "FAIL [$label]: $*" >&2
	printf '%s\n' "$*" >"$T/result.$label"
	for f in "$err" "$out"; do
		if [ -s "$f" ]; then
			echo "--- $(basename "$f") ---" >&2
			cat "$f" >&2
		fi
	done
	if [ -n "$current" ]; then
		echo "--- session log ---" >&2
		"$client" session logs --session "$current" >&2 || true
	fi
	exit 1
}
ok() { echo "ok   [$label] $*"; }
# call TOOL ARGS... calls a tool in the current session into $out and fails on an error.
call() {
	t=$1
	shift
	if ! "$client" call "$t" --session "$current" --quiet "$@" >"$out" 2>"$err"; then
		fail "call $t"
	fi
}
# has TEXT fails unless $out contains TEXT (case-insensitive for has_i).
has() { grep -F -- "$1" "$out" >/dev/null || fail "$2: no $1 in the result"; }
has_i() { grep -i -F -- "$1" "$out" >/dev/null || fail "$2: no $1 in the result"; }

run_shell() {
	label=$1
	case $1 in
	cmd)
		value='' want_detect=shell=cmd
		probe_cmd='echo %OS%' probe_re='^Windows_NT$' what='cmd'
		;;
	powershell)
		value=$powershell_exe want_detect=shell=powershell
		# shellcheck disable=SC2016 # PowerShell for the target
		probe_cmd='$PSVersionTable.PSVersion.ToString()' probe_re='^5\.' what='Windows PowerShell 5.1'
		;;
	pwsh)
		[ -n "$pwsh_exe" ] || fail "pwsh is not on PATH"
		value=$pwsh_exe want_detect=shell=powershell
		# shellcheck disable=SC2016 # PowerShell for the target
		probe_cmd='$PSVersionTable.PSVersion.ToString()' probe_re='^7\.' what='PowerShell 7'
		;;
	bash)
		value=$bash_exe want_detect="shell=unknown ($bash_exe)"
		# shellcheck disable=SC2016 # bash for the target
		probe_cmd='echo "bash $BASH_VERSION"' probe_re='^bash [0-9]' what='Git for Windows bash'
		;;
	*) fail "unknown shell (use cmd, powershell, pwsh or bash)" ;;
	esac
	echo
	echo "=== DefaultShell: $label ($what) ==="

	set_default_shell "$value" >"$out" 2>"$err" || fail "cannot set DefaultShell=${value:-(unset)} and restart sshd"
	sed 's/^/     /' "$out"
	[ "$(sed -n 's/^DefaultShell=//p' "$out")" = "$value" ] || fail "DefaultShell does not read back as ${value:-(unset)}"
	[ "$(sed -n 's/^sshd=//p' "$out")" = Running ] || fail "sshd is not running after the restart"
	ok "DefaultShell=${value:-(unset)}, sshd restarted"

	# The login shell is the one set: the command below prints the expected line only in that shell.
	i=0
	until "$scripts/remote.sh" "$host_alias" "$probe_cmd" </dev/null >"$out" 2>"$err"; do
		i=$((i + 1))
		[ "$i" -lt 10 ] || fail "ssh to 127.0.0.1:$port"
		sleep 1
	done
	shell_version=$(tr -d '\r' <"$out" | grep -E -- "$probe_re" | head -n 1 || true)
	[ -n "$shell_version" ] || fail "the login shell is not $what after setting DefaultShell (output of $probe_cmd: $(tr -d '\r' <"$out" | head -n 3))"
	if [ "$label" = cmd ]; then
		"$scripts/remote.sh" "$host_alias" ver </dev/null >"$out" 2>"$err" || fail "ver"
		shell_version="$shell_version, $(tr -d '\r' <"$out" | grep -v '^$' | head -n 1)"
	fi
	ok "login shell: $what ($shell_version)"

	if ! "$scripts/detect.sh" "$host_alias" >"$out" 2>"$err"; then
		fail "detect.sh"
	fi
	[ "$(sed -n 1p "$out")" = "windows-$goarch" ] || fail "detect.sh: expected windows-$goarch"
	[ "$(sed -n 2p "$out")" = "$want_detect" ] || fail "detect.sh: expected $want_detect"
	ok "detect.sh: windows-$goarch, $want_detect"

	if ! "$scripts/deploy.sh" "$host_alias" "windows-$goarch" >"$out" 2>"$err"; then
		fail "deploy.sh"
	fi
	path=$(tail -n 1 "$out" | sed -n 's/^deployed: \([^ ]*\) (version .*/\1/p')
	[ -n "$path" ] || fail "deploy.sh: no deployed: line (the binary must be uploaded through this shell)"
	ok "deploy.sh: $path"
	printf '%s\n' "$path" >"$T/path.$label"

	if ! BACKSCRATCHER_BRIDGE=$client "$scripts/status.sh" "$host_alias" "$path" >"$out" 2>"$err"; then
		fail "status.sh"
	fi
	has 'status: consistent' status.sh
	ok "status.sh"

	if ! "$scripts/probe.sh" "$host_alias" "$path" >"$out" 2>"$err"; then
		fail "probe.sh"
	fi
	has 'OK: ' probe.sh
	has 'sys_get_info' probe.sh
	ok "probe.sh"

	# The option value must reach backscratcher unchanged through the login shell: probe.sh passes it with
	# --args-b64, made by the local backscratcher (the same binary), and the value is written the same way
	# for every shell. sys_get_info lists the allowed paths.
	if ! BACKSCRATCHER_PROBE_INFO=1 BACKSCRATCHER_BRIDGE=$client "$scripts/probe.sh" "$host_alias" "$path" --allow-path "$odd" >"$out" 2>"$err"; then
		fail "probe.sh with an option value that needs quoting"
	fi
	has 'OK: ' "probe.sh with sys_get_info"
	if ! sed -n '/^sys_get_info:$/{n;p;}' "$out" | "$py" "$Tm/odd.py" "$Tm/odd.txt" >"$T/odd.out" 2>&1; then
		cat "$T/odd.out" >&2
		fail "probe.sh (--args-b64): sys_get_info does not report --allow-path unchanged"
	fi
	ok "probe.sh (--args-b64): --allow-path with space, double quote, single quote, dollar and backslash arrives unchanged ($(sed -n 's/^received //p' "$T/odd.out"))"

	# The nested route has its own result: a failure there does not stop the checks of the direct route.
	set +e
	(
		set -e
		run_nested "$label" "$path"
	)
	set -e

	current=bsw-$label
	if ! "$client" session start --detach --session "$current" --forward-local-allow-host "127.0.0.1:$cport" -- \
		"$ssh_exe" -F "$Tm/ssh_config" -T "$host_alias" "$path" --mcp --allow-write --permit-forward-local >"$out" 2>"$err"; then
		fail "session start"
	fi
	ok "session start"

	call sys_get_info
	has '"os":"windows"' sys_get_info
	has "\"arch\":\"$goarch\"" sys_get_info
	has_i "$user" sys_get_info
	ok "sys_get_info: windows $goarch"

	# exec_run runs PowerShell by default on Windows, whatever the login shell of sshd is.
	# shellcheck disable=SC2016 # PowerShell for the target
	call exec_run command='[Console]::Out.Write("bs-ssh-windows-exec:" + $env:USERNAME)'
	has '"exit_code":0' exec_run
	has_i "\"stdout\":\"bs-ssh-windows-exec:$user\"" exec_run
	ok "exec_run"

	# The target is this machine: fs_write writes into the temporary directory of this script.
	call fs_write path="$Tm/fs-$label.py" content=@"$Tm/listener.py"
	call fs_read path="$Tm/fs-$label.py"
	has 'server.serve_forever()' fs_read
	ok "fs_write, fs_read"

	# shellcheck disable=SC2016 # PowerShell for the target
	call env_init command='$env:BS_SSH_WINDOWS_VAR = "bs-ssh-windows-env"'
	has '"applied":true' env_init
	# shellcheck disable=SC2016 # PowerShell for the target
	call exec_run command='[Console]::Out.Write($env:BS_SSH_WINDOWS_VAR)'
	has '"stdout":"bs-ssh-windows-env"' "env_init in exec_run"
	ok "env_init"

	: >"$T/fwd.log"
	call forward_open direction=local host=127.0.0.1 port="$cport"
	lport=$(sed -n 's/.*"listen_port":\([0-9][0-9]*\).*/\1/p' "$out")
	[ -n "$lport" ] || fail "forward_open: no listen_port"
	if ! curl -sS --noproxy '*' --max-time 10 "http://127.0.0.1:$lport/bs-ssh-windows-$label" >"$out" 2>"$err"; then
		fail "request through the local forward"
	fi
	has bs-ssh-windows-ok "local forward response"
	n=$(tr -d '\r' <"$T/fwd.log" | grep -c -x -F "/bs-ssh-windows-$label" || true)
	[ "$n" = 1 ] || fail "local forward request count: $n"
	ok "forward_open: 127.0.0.1:$lport -> target 127.0.0.1:$cport"

	"$client" session stop --session "$current" >"$out" 2>"$err" || fail "session stop"
	current=
	ok "session stop"

	# The binary is removed so that the next shell uploads it again. The target process may still be
	# exiting after the session ended.
	i=0
	until "$scripts/uninstall.sh" "$host_alias" "$path" >"$out" 2>"$err"; do
		i=$((i + 1))
		[ "$i" -lt 10 ] || fail "uninstall.sh"
		sleep 1
	done
	ok "uninstall.sh"
	printf 'passed\n' >"$T/result.$label"
}

# run_nested SHELL PATH checks the nested route with the binary deployed at PATH (N1: probe.sh; N2: the
# option value of the direct route, reported by sys_get_info). It runs in a subshell.
run_nested() {
	label=$1-nested
	BACKSCRATCHER_SSH_OPTS=$nested_opts
	# The ssh client that the login shell of the jump host finds, for the log (the warnings of the local ssh
	# are left out).
	"$scripts/remote.sh" "$host_alias" 'ssh -V' </dev/null >"$out" 2>&1 || true
	ok "ssh on the jump host: $(tr -d '\r' <"$out" | grep -E '^OpenSSH' | head -n 1 || true)"
	if ! "$scripts/probe.sh" "$nested_route" "$2" >"$out" 2>"$err"; then
		fail "N1 probe.sh over $nested_route"
	fi
	has 'OK: ' "N1 probe.sh over $nested_route"
	has 'sys_get_info' "N1 probe.sh over $nested_route"
	ok "N1 probe.sh over $nested_route"

	if ! BACKSCRATCHER_PROBE_INFO=1 BACKSCRATCHER_BRIDGE=$client "$scripts/probe.sh" "$nested_route" "$2" --allow-path "$odd" >"$out" 2>"$err"; then
		fail "N2 probe.sh over $nested_route with an option value that needs quoting"
	fi
	has 'OK: ' "N2 probe.sh over $nested_route with sys_get_info"
	if ! sed -n '/^sys_get_info:$/{n;p;}' "$out" | "$py" "$Tm/odd.py" "$Tm/odd.txt" >"$T/odd.out" 2>&1; then
		cat "$T/odd.out" >&2
		fail "N2 probe.sh over $nested_route (--args-b64): sys_get_info does not report --allow-path unchanged"
	fi
	ok "N2 probe.sh over $nested_route (--args-b64): --allow-path arrives unchanged ($(sed -n 's/^received //p' "$T/odd.out"))"
	printf 'passed\n' >"$T/result.$label"
}

failed=0
for s in $shells; do
	set +e
	(
		set -e
		run_shell "$s"
	)
	rc=$?
	set -e
	# A session that a failed run left behind.
	"$client" session stop --session "bsw-$s" >/dev/null 2>&1 || true
	# The target is this machine: remove a binary that a failed run left behind, so that the next shell
	# uploads it again.
	if [ "$rc" -ne 0 ] && [ -s "$T/path.$s" ]; then
		left=$(cygpath -u "$(cat "$T/path.$s")")
		i=0
		while [ -e "$left" ] && [ "$i" -lt 10 ]; do
			rm -f "$left" 2>/dev/null || sleep 1
			i=$((i + 1))
		done
		[ ! -e "$left" ] || echo "WARNING: could not remove $left" >&2
	fi
	if [ "$rc" -ne 0 ]; then
		failed=1
		[ -s "$T/result.$s" ] || printf 'exit status %s\n' "$rc" >"$T/result.$s"
	fi
done

echo
echo "=== summary ==="
for s in $shells; do
	for r in "$s" "$s-nested"; do
		v=$(cat "$T/result.$r" 2>/dev/null || echo "not run")
		case $r in
		*-nested) name="$s nested ($nested_route)" ;;
		*) name="$s direct" ;;
		esac
		if [ "$v" = passed ]; then
			echo "PASS $name"
		else
			echo "FAIL $name: $v"
			failed=1
		fi
	done
done
[ "$failed" -eq 0 ] || exit 1
