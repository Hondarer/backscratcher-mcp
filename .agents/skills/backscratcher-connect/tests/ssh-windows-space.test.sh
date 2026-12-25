#!/bin/sh
# End-to-end test of the skill's scripts over SSH to a Windows user whose name contains a space, run from Git
# for Windows bash against the OpenSSH server of this machine (127.0.0.1). The script creates the local user
# "BS Test" (with its profile), authorizes the test key for it, and runs detect.sh, deploy.sh, status.sh,
# probe.sh and uninstall.sh as that user, with the default locations and with --persistent. In between, it checks
# the process names of the socket lists, as this user is not an administrator. The profile path
# C:\Users\BS Test has a space, so deploy.sh must use its 8.3 short name (C:/Users/BSTEST~1/...).
# The script skips (exit 0, with a "SKIPPED" line that says why) when the user or its profile cannot be
# created, or when the volume has no short name for the profile: the part is then unverified, not failed.
# The user and its profile are removed at the end. The default shell of sshd is left as it is.
#
# Requirements: sshd is installed and running, the test key is authorized for the current user (as for
# ssh-windows.test.sh), and the script runs elevated (it creates a user).
# Usage: ssh-windows-space.test.sh BACKSCRATCHER_EXE IDENTITY_FILE
# Environment:
#   BACKSCRATCHER_TEST_PORT    port of sshd (default 22)
set -eu

usage() {
	echo "usage: ssh-windows-space.test.sh BACKSCRATCHER_EXE IDENTITY_FILE" >&2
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
for c in cygpath ssh iconv base64 powershell; do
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
if [ ! -f "$key" ] || [ ! -f "$key.pub" ]; then
	echo "no such file: $2 (and $2.pub)" >&2
	exit 1
fi
client=$(cd "$(dirname "$client")" && pwd)/$(basename "$client")
key=$(cd "$(dirname "$key")" && pwd)/$(basename "$key")
skill=$(cd "$(dirname "$0")/.." && pwd)
# shellcheck source=../scripts/ps.sh
. "$skill/scripts/ps.sh"
port=${BACKSCRATCHER_TEST_PORT:-22}

# Paths given to native programs are converted with cygpath here, so Git for Windows must not convert
# arguments on its own.
MSYS_NO_PATHCONV=1
MSYS2_ARG_CONV_EXCL='*'
export MSYS_NO_PATHCONV MSYS2_ARG_CONV_EXCL

host_alias=bs-ssh-windows-space
test_user="BS Test"
# No spaces in the path: BACKSCRATCHER_SSH_OPTS is split into words.
T=$(mktemp -d /tmp/bs-ssh-windows-space.XXXXXX)
Tm=$(cygpath -m "$T")
out=$T/out
err=$T/err
created=
sid=
# The session of check_names. Its files stay in the directory of this test.
sess=bsw-space
BACKSCRATCHER_SESSION_DIR=$Tm/sessions
export BACKSCRATCHER_SESSION_DIR

# run_ps SCRIPT runs a PowerShell script on this machine (Windows PowerShell 5.1) and prints its output.
run_ps() {
	_c=$(ps_encode "$1") || return 1
	# The command line holds several words (no quotes, $ or %).
	# shellcheck disable=SC2086
	if $_c </dev/null >"$T/ps.out" 2>&1; then _rc=0; else _rc=$?; fi
	tr -d '\r' <"$T/ps.out"
	return "$_rc"
}

# The single-quoted text is PowerShell: $ must reach it unexpanded.
# shellcheck disable=SC2016
cleanup() {
	"$client" session stop --session "$sess" >/dev/null 2>&1 || true
	if [ -n "$created" ]; then
		BS_TEST_SID=$sid
		export BS_TEST_SID
		run_ps '$ErrorActionPreference = "Continue"
# The profile stays loaded for a moment after the last SSH session ends; retry its removal.
if ($env:BS_TEST_SID) {
	for ($i = 0; $i -lt 10; $i++) {
		try { Get-CimInstance Win32_UserProfile | Where-Object SID -eq $env:BS_TEST_SID | Remove-CimInstance -ErrorAction Stop; break } catch { Start-Sleep -Seconds 2 }
	}
}
Remove-LocalUser -Name $env:BS_TEST_USER
"removed the user"' >"$T/cleanup.out" 2>&1 || echo "WARNING: could not remove the user $test_user" >&2
		sed 's/^/cleanup: /' "$T/cleanup.out"
	fi
	rm -rf "$T"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

fail() {
	echo "FAIL: $*" >&2
	for f in "$err" "$out"; do
		if [ -s "$f" ]; then
			echo "--- $(basename "$f") ---" >&2
			cat "$f" >&2
		fi
	done
	exit 1
}
skip() {
	echo "SKIPPED (unverified): $*"
	echo "::warning::ssh-windows-space.test.sh skipped: $*"
	exit 0
}
has() { grep -F -- "$1" "$out" >/dev/null || fail "$2: no $1 in the output"; }

# A password that meets the complexity rules; it lives only in this process and the environment of the
# PowerShell commands.
BS_TEST_PW="Aa1!$(head -c 18 /dev/urandom | base64 | tr -d '/+=\n')"
BS_TEST_USER=$test_user
BS_TEST_PUB=$(tr -d '\r' <"$key.pub")
export BS_TEST_PW BS_TEST_USER BS_TEST_PUB

# Creates the user, its profile and ~/.ssh/authorized_keys. Prints "key=value" lines: created=1 once the user
# exists, sid, profile, short (the 8.3 form of the profile, only when it has no space) or skip=<reason>.
# The single-quoted text is PowerShell: $ must reach it unexpanded.
# shellcheck disable=SC2016
if ! run_ps '$ErrorActionPreference = "Stop"
$name = $env:BS_TEST_USER
try {
	$sec = ConvertTo-SecureString $env:BS_TEST_PW -AsPlainText -Force
	New-LocalUser -Name $name -Password $sec -AccountNeverExpires -PasswordNeverExpires | Out-Null
} catch {
	"skip=could not create the local user: " + $_.Exception.Message
	exit 0
}
"created=1"
try {
	$sid = (New-Object Security.Principal.NTAccount($name)).Translate([Security.Principal.SecurityIdentifier]).Value
	"sid=" + $sid
	try { Add-LocalGroupMember -Group "Users" -Member $name -ErrorAction Stop } catch { "note=Add-LocalGroupMember: " + $_.Exception.Message }
	# An AllowGroups line in sshd_config (the runner image has one) admits only members of the groups it
	# names: join the first one other than Administrators that exists, else Administrators (sshd then reads
	# the key of the test, which the job authorized for its administrator, from administrators_authorized_keys).
	$conf = Join-Path $env:ProgramData "ssh\sshd_config"
	$allow = @()
	if (Test-Path -LiteralPath $conf) {
		foreach ($line in Get-Content -LiteralPath $conf) {
			if ($line -match "^\s*AllowGroups\s+(.+)$") { $q = [char]34; $allow += [regex]::Matches($Matches[1], $q + "[^" + $q + "]+" + $q + "|\S+") | ForEach-Object { $_.Value.Trim($q) } }
		}
	}
	if ($allow.Count -gt 0) {
		"note=AllowGroups: " + ($allow -join ", ")
		$group = $allow | Where-Object { $_ -notmatch "^administrators$" -and (Get-LocalGroup -Name $_ -ErrorAction SilentlyContinue) } | Select-Object -First 1
		if (-not $group) { $group = "Administrators" }
		Add-LocalGroupMember -Group $group -Member $name
		"note=joined the group " + $group
	}
	Add-Type -Namespace Bs -Name Prof -MemberDefinition ("[DllImport(" + [char]34 + "userenv.dll" + [char]34 + ", CharSet = CharSet.Unicode)] public static extern int CreateProfile(string sid, string name, System.Text.StringBuilder path, uint size);")
	$sb = New-Object Text.StringBuilder 260
	$hr = [Bs.Prof]::CreateProfile($sid, $name, $sb, 260)
	if ($hr -ne 0 -and $hr -ne -2147024713) { throw ("CreateProfile returned " + $hr) }
	$profile = $sb.ToString()
	if (-not $profile) { $profile = (Get-CimInstance Win32_UserProfile | Where-Object SID -eq $sid).LocalPath }
	if (-not $profile -or -not (Test-Path -LiteralPath $profile)) { throw "the profile directory does not exist" }
	"profile=" + $profile
	$fso = New-Object -ComObject Scripting.FileSystemObject
	$short = $fso.GetFolder($profile).ShortPath
	if ($short -match "\s") { "skip=the volume has no short (8.3) name for " + $profile; exit 0 }
	"short=" + $short
	$dir = Join-Path $profile ".ssh"
	New-Item -ItemType Directory -Force $dir | Out-Null
	$file = Join-Path $dir "authorized_keys"
	[IO.File]::WriteAllText($file, $env:BS_TEST_PUB.Trim() + "`n", [Text.UTF8Encoding]::new($false))
	$acl = & icacls.exe $file /inheritance:r /grant ($name + ":F") /grant "*S-1-5-18:F" /grant "*S-1-5-32-544:F"
	if ($LASTEXITCODE -ne 0) { throw ("icacls failed: " + ($acl -join " ")) }
	# sshd (StrictModes) accepts the file only when the user, SYSTEM or Administrators own it.
	foreach ($p in @($dir, $file)) {
		$acl = & icacls.exe $p /setowner $name
		if ($LASTEXITCODE -ne 0) { throw ("icacls /setowner failed: " + ($acl -join " ")) }
	}
} catch {
	"skip=could not prepare the user: " + $_.Exception.Message
	exit 0
}' >"$out" 2>"$err"; then
	cat "$out" "$err" >&2
	[ -z "$(sed -n 's/^created=//p' "$out")" ] || created=1
	skip "the PowerShell script that prepares the user failed"
fi
[ -z "$(sed -n 's/^created=//p' "$out")" ] || created=1
sid=$(sed -n 's/^sid=//p' "$out" | head -n 1)
sed -n 's/^note=/note: /p' "$out"
reason=$(sed -n 's/^skip=//p' "$out" | head -n 1)
[ -z "$reason" ] || skip "$reason"
profile=$(sed -n 's/^profile=//p' "$out" | head -n 1)
short=$(sed -n 's/^short=//p' "$out" | head -n 1)
echo "user: $test_user, profile $profile, short name $short"

programdata=$(cygpath -u "${PROGRAMDATA:-C:\\ProgramData}")
if [ -r "$programdata/ssh/ssh_host_ed25519_key.pub" ]; then
	hostkey=$(cut -d' ' -f1,2 "$programdata/ssh/ssh_host_ed25519_key.pub" | tr -d '\r')
else
	fail "cannot read $programdata/ssh/ssh_host_ed25519_key.pub"
fi
printf '%s %s\n' "$host_alias" "$hostkey" >"$T/known_hosts"
cat >"$T/ssh_config" <<EOF
Host $host_alias
	HostName 127.0.0.1
	Port $port
	User "$test_user"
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

# A copy of the skill with bin/ holding the binary, as make dist would leave it.
mkdir "$T/skill" "$T/skill/bin"
cp -R "$skill/scripts" "$T/skill/"
cp "$client" "$T/skill/bin/backscratcher-windows-$goarch.exe"
version=$("$client" --version | tr -d '\r' | sed -n 's/^backscratcher //p' | head -n 1)
echo "$version" >"$T/skill/bin/VERSION"
scripts=$T/skill/scripts

# The login as the user must work before the scripts run; a refusal here (the account cannot log on over SSH
# on this image) is a skip, not a failure of the scripts.
i=0
until ssh -F "$T/ssh_config" -T "$host_alias" 'echo bs-space-login-ok' >"$out" 2>"$err"; do
	i=$((i + 1))
	if [ "$i" -ge 5 ]; then
		cat "$err" >&2
		# The reason sshd refused the login, for the CI log.
		# shellcheck disable=SC2016
		run_ps 'Get-WinEvent -LogName OpenSSH/Operational -MaxEvents 15 -ErrorAction SilentlyContinue | ForEach-Object { $_.TimeCreated.ToString("s") + " " + $_.Message }' | sed 's/^/sshd: /' >&2 || true
		skip "the SSH login as $test_user does not work on this machine"
	fi
	sleep 2
done
echo "ok   ssh login as $test_user"

# detect.sh
"$scripts/detect.sh" "$host_alias" >"$out" 2>"$err" || fail "detect.sh"
# The first line is the platform; a second line names the default shell of sshd.
[ "$(tr -d '\r' <"$out" | head -n 1)" = "windows-$goarch" ] || fail "detect.sh: expected windows-$goarch"
echo "ok   detect.sh: windows-$goarch"

# check_names PATH: as this user, net_list_listeners and net_list_connections name the owning processes. It
# also prints whether tasklist is refused in this logon, which is the case that the check is for.
check_names() {
	if ssh -F "$T/ssh_config" -T "$host_alias" 'tasklist /nh' >"$out" 2>"$err" </dev/null; then
		echo "note: tasklist works in this logon"
	else
		# Lines that start with ** are warnings of ssh.
		echo "note: tasklist fails in this logon: $(tr -d '\r' <"$err" | grep -v '^\*\*' | tr '\n' ' ')"
	fi
	"$client" session start --detach --session "$sess" -- ssh -F "$Tm/ssh_config" -T "$host_alias" "$1" --mcp >"$out" 2>"$err" || fail "session start"
	for t in net_list_listeners net_list_connections; do
		"$client" call "$t" --session "$sess" --quiet >"$out" 2>"$err" || fail "$t"
		grep -E "\"(local_)?port\":$port,[^}]*\"process\":\"sshd" "$out" >/dev/null || fail "$t: no process name for port $port"
		echo "ok   $t: process names"
	done
	"$client" session stop --session "$sess" >"$out" 2>"$err" || fail "session stop"
}

# check_flow LABEL [--persistent]: deploy.sh, status.sh and uninstall.sh without a destination path (the
# default locations, or only the persistent one with --persistent), and probe.sh on the deployed path.
check_flow() {
	label=$1
	shift
	"$scripts/deploy.sh" "$@" "$host_alias" "windows-$goarch" >"$out" 2>"$err" || fail "deploy.sh $label"
	deployed=$(tail -n 1 "$out" | tr -d '\r' | sed -n 's/^\(deployed\|up to date\): \([^ ]*\) (version .*/\2/p')
	[ -n "$deployed" ] || fail "deploy.sh $label: no destination path"
	case $deployed in
	*" "*) fail "deploy.sh $label: the destination path has a space: $deployed" ;;
	esac
	case $deployed in
	*~*) ;;
	*) fail "deploy.sh $label: the destination path is not a short-name path: $deployed" ;;
	esac
	echo "ok   deploy.sh $label: $deployed"
	BACKSCRATCHER_BRIDGE=$client "$scripts/status.sh" "$@" "$host_alias" >"$out" 2>"$err" || fail "status.sh $label"
	has 'status: consistent' "status.sh $label"
	echo "ok   status.sh $label"
	[ $# -gt 0 ] || check_names "$deployed"
	"$scripts/probe.sh" "$host_alias" "$deployed" >"$out" 2>"$err" || fail "probe.sh $label"
	has 'OK: ' "probe.sh $label"
	echo "ok   probe.sh $label"
	"$scripts/uninstall.sh" "$@" "$host_alias" >"$out" 2>"$err" || fail "uninstall.sh $label"
	has 'removed: ' "uninstall.sh $label"
	echo "ok   uninstall.sh $label"
}
check_flow "(default locations)"
check_flow "(--persistent)" --persistent
echo "ok   all"
