#!/bin/sh
# shellcheck disable=SC2015,SC2016 # "check && ok || bad" lines (ok never fails), and literal $ in expected PowerShell text
# Offline test for the command construction of backscratcher-connect/scripts/deploy.sh that deploy.test.sh
# does not run: the PowerShell commands for a Windows target, and the switch from the first default path to the
# second. remote.sh is replaced by a stub that logs each command (decoding -EncodedCommand) and answers as a
# target would.
# Usage: sh tests/deploy-targets.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/scripts/lib" "$T/bin"
cp "$SKILL/scripts/deploy.sh" "$SKILL/scripts/ps.sh" "$SKILL/scripts/target.sh" "$T/scripts/"
cp "$SKILL/scripts/lib/posix.sh" "$T/scripts/lib/"
cat >"$T/scripts/remote.sh" <<'EOF'
#!/bin/sh
# Logs a line "=== ROUTE" and then the command (a PowerShell command decoded), and answers by the kind of
# command. The upload reads its standard input; STUB_FAIL_UPLOAD makes an upload to a path containing that text fail before it writes (for a
# Linux target: its directory is reported as unsafe by the prepare command), and STUB_CUT_UPLOAD makes one fail
# while it writes.
cmd=$2
case $cmd in
*-EncodedCommand*)
	printf '%s\n' "$cmd" >>"$STUB_RAW"
	text=$(printf '%s' "${cmd##* }" | base64 -d | iconv -f UTF-16LE -t UTF-8)
	;;
*) text=$cmd ;;
esac
{ printf '=== %s\n' "$1"; printf '%s\n' "$text"; } >>"$STUB_LOG"
case $text in
*'for p; do'*)
	# The prepare command of a Linux target: one block per candidate of its "set --" line.
	echo uid=1000
	echo headc=yes
	echo glibc=no
	for c in $(printf '%s\n' "$text" | sed -n 's/^set -- //p' | sed 's/\$uid/1000/g'); do
		echo "path=$c"
		if [ -n "${STUB_FAIL_UPLOAD:-}" ] && printf '%s' "$c" | grep -q -F -e "$STUB_FAIL_UPLOAD"; then
			echo dir-exists
			echo "unsafe=unsafe directory (owned by uid 0)"
		fi
	done
	;;
*GetTempPath*) printf '%s' "${STUB_WIN_OUT:-C:\\Users\\u\\AppData\\Local\\Temp\\$(printf '\r')
C:\\Users\\u\\AppData\\Local$(printf '\r')
}" ;;
'id -u') echo 1000 ;;
*"echo writing"*)
	cat >/dev/null
	echo writing
	echo "bin=$STUB_SUM"
	;;
*'$o = [IO.File]::Create'*)
	if [ -n "${STUB_FAIL_UPLOAD:-}" ] && printf '%s' "$text" | grep -q -F -e "$STUB_FAIL_UPLOAD"; then
		echo "Access denied" >&2
		exit 1
	fi
	cat >/dev/null
	echo writing
	if [ -n "${STUB_CUT_UPLOAD:-}" ] && printf '%s' "$text" | grep -q -F -e "$STUB_CUT_UPLOAD"; then
		exit 1
	fi
	echo "$STUB_SUM"
	;;
*'sed "s/^/v:/"'*) echo "v:backscratcher test" ;;
*'--version'*) echo "backscratcher test" ;;
esac
exit 0
EOF
chmod +x "$T/scripts/deploy.sh" "$T/scripts/remote.sh"
echo test >"$T/bin/VERSION"
printf 'windows binary\n' >"$T/bin/backscratcher-windows-amd64.exe"
printf 'linux binary\n' >"$T/bin/backscratcher-linux-amd64"
if command -v sha256sum >/dev/null 2>&1; then sum() { sha256sum "$1" | cut -d' ' -f1; }; else sum() { shasum -a 256 "$1" | cut -d' ' -f1; }; fi
STUB_LOG=$T/log STUB_RAW=$T/raw
export STUB_LOG STUB_RAW

fails=0
ok() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fails=$((fails + 1)); }
has() { grep -q -F -e "$1" "$T/log"; } # the log (decoded commands) contains the text
run() { : >"$T/log"; : >"$T/raw"; sh "$T/scripts/deploy.sh" "$@" >"$T/out" 2>"$T/err"; }
show() { sed 's/^/     /' "$T/out" "$T/err" "$T/log"; }

# 1. Windows, explicit path: the commands are single-line Base64 PowerShell, and the script has the upload steps.
STUB_SUM=$(sum "$T/bin/backscratcher-windows-amd64.exe" | tr 'a-f' 'A-F')
export STUB_SUM
p=C:/Users/u/bin/backscratcher.exe
if run hop windows-amd64 "$p" && grep -q "^deployed: $p (version test, sha256 " "$T/out"; then ok "Windows: the deployment succeeds"; else bad "Windows: the deployment failed"; show; fi
has "\$p = '$p'" && ok "Windows: the destination path is in the script" || bad "Windows: no destination path"
has '$o = [IO.File]::Create($p + ".new")' && ok "Windows: the upload goes to a .new file" || bad "Windows: no .new file"
has 'OpenStandardInput' && has 'IO.FileStream' && ok "Windows: standard input is read as an asynchronous stream" || bad "Windows: no stdin read"
has "if (\$h -ne '$(sum "$T/bin/backscratcher-windows-amd64.exe")')" && ok "Windows: the hash is checked before the move" || bad "Windows: no hash check"
has '[IO.File]::Replace($p + ".new", $p, $null)' && ok "Windows: the .new file is moved into place" || bad "Windows: no move"
has "& '$p' --version" && ok "Windows: the binary is run with --version" || bad "Windows: no version run"
has 'Test-Path -LiteralPath (Split-Path $p) -PathType Container' && ok "Windows: the query checks the parent directory" || bad "Windows: no query"
# Every command is sent as one line of Base64 without quotes, $ or %.
if [ -s "$T/raw" ] && ! grep -v -E '^powershell -NoProfile -NonInteractive -EncodedCommand [A-Za-z0-9+/=]+$' "$T/raw" | grep -q .; then ok "Windows: every command is one line of Base64"; else bad "Windows: a command is not a one-line EncodedCommand"; sed 's/^/     /' "$T/raw"; fi

# 2. Windows, default paths: %TEMP% and %LOCALAPPDATA% from the target, with CR and backslashes normalized; a failure
# of the first path (nothing written) leads to the second, and nothing is removed there.
STUB_FAIL_UPLOAD=Temp/backscratcher/backscratcher.exe
export STUB_FAIL_UPLOAD
if run hop windows-amd64 && grep -q '^deployed: C:/Users/u/AppData/Local/Programs/backscratcher/backscratcher.exe (version test' "$T/out"; then
	ok "Windows: the second default path is used when the first fails"
else
	bad "Windows: no switch to the second default path"; show
fi
grep -q "skipped\|could not install at C:/Users/u/AppData/Local/Temp/backscratcher/backscratcher.exe" "$T/err" && ok "Windows: the first path's failure is reported" || bad "Windows: no failure message for the first path"
has '[IO.File]::Delete($f)' && bad "Windows: a removal was sent although nothing was written" || ok "Windows: nothing is removed when nothing was written"
unset STUB_FAIL_UPLOAD
# An upload that breaks while writing leaves a .new file, which is removed; a binary installed before is not.
STUB_CUT_UPLOAD=Temp/backscratcher/backscratcher.exe
export STUB_CUT_UPLOAD
if run hop windows-amd64 && grep -q '^deployed: C:/Users/u/AppData/Local/Programs/backscratcher/backscratcher.exe (version test' "$T/out" &&
	has "\$p = 'C:/Users/u/AppData/Local/Temp/backscratcher/backscratcher.exe'; foreach (\$f in @( (\$p + \".new\"))) { try { [IO.File]::Delete(\$f) }"; then
	ok "Windows: the .new file of a broken upload is removed"
else
	bad "Windows: no removal of the .new file of a broken upload"; show
fi
unset STUB_CUT_UPLOAD
if run hop windows-amd64 && grep -q '^deployed: C:/Users/u/AppData/Local/Temp/backscratcher/backscratcher.exe (version test' "$T/out"; then
	ok "Windows: the first default path is used when it works"
else
	bad "Windows: the first default path was not used"; show
fi
# --persistent uses only %LOCALAPPDATA%.
STUB_FAIL_UPLOAD=Temp/backscratcher/backscratcher.exe
export STUB_FAIL_UPLOAD
if run --persistent hop windows-amd64 && grep -q '^deployed: C:/Users/u/AppData/Local/Programs/backscratcher/backscratcher.exe (version test' "$T/out" && ! grep -q 'Temp/backscratcher' "$T/err"; then
	ok "Windows: --persistent uses only the second default path"
else
	bad "Windows: --persistent"; show
fi
unset STUB_FAIL_UPLOAD
# A candidate without a short name is skipped with a message; the other one is used.
STUB_WIN_OUT=$(printf 'NOSHORTNAME\r\nC:\\Users\\TESTUS~1\\AppData\\Local\r\n')
export STUB_WIN_OUT
if run hop windows-amd64 && grep -q '^deployed: C:/Users/TESTUS~1/AppData/Local/Programs/backscratcher/backscratcher.exe (version test' "$T/out" && grep -q '^skipped %TEMP%: .*no short' "$T/err"; then
	ok "Windows: a candidate without a short name is skipped and the short-name path is used"
else
	bad "Windows: no skip of a candidate without a short name"; show
fi
STUB_WIN_OUT=$(printf 'NOSHORTNAME\r\nNOSHORTNAME\r\n')
if run hop windows-amd64; then bad "Windows: success without a usable candidate"; elif grep -q 'give REMOTE_PATH, a path without spaces' "$T/err"; then ok "Windows: no usable candidate asks for REMOTE_PATH"; else bad "Windows: no message without a usable candidate"; show; fi
unset STUB_WIN_OUT
if run hop windows-amd64 'C:/a b/x.exe'; then bad "Windows: a path with a space was accepted"; else grep -q 'skipped C:/a b/x.exe' "$T/err" && ok "Windows: a path with a space is rejected" || bad "Windows: no rejection message"; fi
if run hop windows-amd64 'C:\Users\u\bin\backscratcher.exe' && has "\$p = 'C:\\Users\\u\\bin\\backscratcher.exe'"; then ok "Windows: a backslash path is accepted"; else bad "Windows: a backslash path was refused"; show; fi

# 3. Linux, default paths: /tmp/backscratcher-<uid>/backscratcher first, .local/bin/backscratcher when it fails.
STUB_SUM=$(sum "$T/bin/backscratcher-linux-amd64")
export STUB_SUM
if run hop linux-amd64 && grep -q '^deployed: /tmp/backscratcher-1000/backscratcher (version test' "$T/out"; then
	ok "Linux: the first default path uses the user ID of the target"
else
	bad "Linux: the first default path"; show
fi
STUB_FAIL_UPLOAD=/tmp/backscratcher-1000
export STUB_FAIL_UPLOAD
if run hop linux-amd64 && grep -q '^deployed: .local/bin/backscratcher (version test' "$T/out" && grep -q 'could not install at /tmp/backscratcher-1000/backscratcher' "$T/err"; then
	ok "Linux: the second default path is used when the first is unsafe"
else
	bad "Linux: no switch to the second default path"; show
fi
# A rejected directory (nothing written) is never cleaned up: no rm of the first path was sent.
if grep -q '^rm -f /tmp/backscratcher-1000/backscratcher' "$T/log"; then bad "Linux: a rejected directory was cleaned up"; else ok "Linux: a rejected directory is left alone"; fi
unset STUB_FAIL_UPLOAD
# Both fail: the exit status is 1 and the message asks for an explicit path.
STUB_FAIL_UPLOAD=backscratcher
export STUB_FAIL_UPLOAD
if run hop linux-amd64; then bad "Linux: failure of both paths was reported as success"; elif grep -q 'no default location worked' "$T/err"; then ok "Linux: failure of both paths is reported"; else bad "Linux: no final message"; show; fi
unset STUB_FAIL_UPLOAD
# The user ID cannot be determined.
cat >"$T/scripts/remote.sh" <<'EOF'
#!/bin/sh
case $2 in
*'for p; do'*) echo nouid; echo "path=/tmp/backscratcher-/backscratcher" ;;
esac
exit 0
EOF
if run hop linux-amd64; then bad "Linux: success without a user ID"; elif grep -q 'could not determine the user ID' "$T/err"; then ok "Linux: a missing user ID stops the deployment"; else bad "Linux: no message for a missing user ID"; show; fi
# --persistent does not need it: only .local/bin/backscratcher is used.
cat >"$T/scripts/remote.sh" <<'EOF'
#!/bin/sh
case $2 in
*'for p; do'*) echo nouid; echo "path=.local/bin/backscratcher" ;;
*'echo writing'*) cat >/dev/null; echo "bin=$STUB_SUM" ;;
*'sed "s/^/v:/"'*) echo "v:backscratcher test" ;;
esac
exit 0
EOF
if run --persistent hop linux-amd64 && grep -q '^deployed: .local/bin/backscratcher (version test' "$T/out"; then ok "Linux: --persistent uses only the second default path"; else bad "Linux: --persistent"; show; fi
# No answer at all from the target.
cat >"$T/scripts/remote.sh" <<'EOF'
#!/bin/sh
exit 1
EOF
if run hop linux-amd64; then bad "Linux: success without an answer"; elif grep -q 'could not run a command on the target' "$T/err"; then ok "Linux: no answer from the target is reported"; else bad "Linux: no message for no answer"; show; fi
# An unknown TYPE and a missing binary.
if run hop plan9-amd64; [ "$?" -eq 2 ] && grep -q 'unknown TYPE' "$T/err"; then ok "an unknown TYPE exits 2"; else bad "an unknown TYPE"; fi
if run hop linux-arm64 /tmp/x; [ "$?" -eq 1 ] && grep -q 'no such file' "$T/err"; then ok "a missing binary exits 1"; else bad "a missing binary"; fi
[ "$fails" -eq 0 ]
