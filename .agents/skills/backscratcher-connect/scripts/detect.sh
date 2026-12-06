#!/bin/sh
# Detects the target host's OS and architecture and prints the binary platform identifier (e.g. linux-amd64).
# On Windows targets a second line names the default shell of sshd (shell=cmd or shell=powershell), which is
# the value of BACKSCRATCHER_PROBE_QUOTE for probe.sh.
#
# Usage: detect.sh ROUTE   (ROUTE as in remote.sh)
set -eu

if [ $# -ne 1 ]; then
	echo "usage: $0 HOST[,HOST...]" >&2
	exit 2
fi
dir=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=ps.sh
. "$dir/ps.sh"

# Probe POSIX targets via uname
if out=$("$dir/remote.sh" "$1" 'uname -sm' 2>/dev/null); then
	case $out in
	Linux\ x86_64* | Linux\ amd64*) echo linux-amd64; exit 0 ;;
	Linux\ aarch64* | Linux\ arm64*) echo linux-arm64; exit 0 ;;
	Linux\ *) echo "unsupported Linux architecture: $out" >&2; exit 1 ;;
	Darwin\ *)
		echo "macOS targets are not supported: backscratcher runs on macOS only as the local bridge" >&2
		exit 1
		;;
	esac
fi

# Windows (also reached when Git for Windows provides a non-Linux uname). The command is sent with
# -EncodedCommand, so it works whether the default shell of sshd is cmd or PowerShell. An unset DefaultShell
# means cmd.
# The single-quoted text is PowerShell for the target: $ must reach it unexpanded.
# shellcheck disable=SC2016
script='$s = (Get-ItemProperty -Path HKLM:\SOFTWARE\OpenSSH -Name DefaultShell -ErrorAction SilentlyContinue).DefaultShell
Write-Output ($env:OS + " " + $env:PROCESSOR_ARCHITECTURE)
if ($s -match "(powershell|pwsh)(\.exe)?$") { "shell=powershell" } elseif (-not $s -or $s -match "cmd(\.exe)?$") { "shell=cmd" } else { "shell=unknown ($s)" }'
out=$("$dir/remote.sh" "$1" "$(ps_encode "$script")" 2>/dev/null | tr -d '\r') || true
type=
case $out in
Windows_NT\ AMD64*) type=windows-amd64 ;;
Windows_NT\ ARM64*) type=windows-arm64 ;;
esac
if [ -n "$type" ]; then
	echo "$type"
	printf '%s\n' "$out" | grep '^shell=' | head -n 1
	exit 0
fi

echo "could not detect the OS of the host (output: ${out:-none})." >&2
exit 1
