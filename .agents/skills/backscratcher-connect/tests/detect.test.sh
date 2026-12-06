#!/bin/sh
# Offline test for backscratcher-connect/scripts/detect.sh. remote.sh is replaced by a stub that answers
# "uname -sm" and the Windows command (sent with -EncodedCommand) as a Linux, macOS or Windows target would.
# Usage: sh tests/detect.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/scripts"
cp "$SKILL/scripts/detect.sh" "$SKILL/scripts/ps.sh" "$T/scripts/"
cat >"$T/scripts/remote.sh" <<'EOF'
#!/bin/sh
# $2 is the command. A POSIX target answers uname; a Windows target fails it and runs the encoded script.
case $2 in
'uname -sm')
	[ -n "${STUB_UNAME:-}" ] || exit 127
	echo "$STUB_UNAME"
	;;
*-EncodedCommand*)
	[ -n "${STUB_WINDOWS:-}" ] || exit 1
	# The script must decode to PowerShell that reads DefaultShell, as the target would run it.
	printf '%s' "${2##* }" | base64 -d | iconv -f UTF-16LE -t UTF-8 >"$STUB_SCRIPT"
	printf "$STUB_WINDOWS"
	;;
*) exit 1 ;;
esac
EOF
chmod +x "$T/scripts/remote.sh" "$T/scripts/detect.sh"
STUB_SCRIPT=$T/script.ps1
export STUB_SCRIPT
fails=0
expect() { # expect DESCRIPTION WANT_EXIT WANT_OUTPUT UNAME WINDOWS
	set +e
	got=$(STUB_UNAME=$4 STUB_WINDOWS=$5 sh "$T/scripts/detect.sh" hop 2>&1)
	rc=$?
	set -e
	if [ "$rc" -eq "$2" ] && [ "$got" = "$3" ]; then echo "ok   $1"; else
		echo "FAIL $1 (exit $rc)"
		printf '%s\n' "$got" | sed 's/^/     /'
		fails=$((fails + 1))
	fi
}
expect "Linux x86_64" 0 linux-amd64 "Linux x86_64" ""
expect "Linux aarch64" 0 linux-arm64 "Linux aarch64" ""
expect "macOS is rejected" 1 "macOS targets are not supported: backscratcher runs on macOS only as the local bridge" "Darwin arm64" ""
expect "Windows with cmd" 0 "windows-amd64
shell=cmd" "" 'Windows_NT AMD64\r\nshell=cmd\r\n'
expect "Windows ARM64 with PowerShell" 0 "windows-arm64
shell=powershell" "" 'Windows_NT ARM64\r\nshell=powershell\r\n'
expect "Git for Windows uname falls through to Windows" 0 "windows-amd64
shell=cmd" "MINGW64_NT-10.0 x86_64" 'Windows_NT AMD64\r\nshell=cmd\r\n'
expect "an unknown host fails" 1 "could not detect the OS of the host (output: none)." "" ""
if grep -q 'HKLM:\\SOFTWARE\\OpenSSH' "$STUB_SCRIPT" && grep -q 'PROCESSOR_ARCHITECTURE' "$STUB_SCRIPT"; then
	echo "ok   the encoded command decodes to the PowerShell script"
else
	echo "FAIL the encoded command does not decode to the PowerShell script"
	sed 's/^/     /' "$STUB_SCRIPT"
	fails=$((fails + 1))
fi
[ "$fails" -eq 0 ]
