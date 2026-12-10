#!/bin/sh
# Launches `backscratcher --mcp` on the target over the route (see remote.sh) and verifies JSON-RPC responses
# for initialize and tools/list. --finish-on-eof makes backscratcher answer both before it exits at the end of
# standard input, so no fixed wait is needed.
#
# Startup options such as --init-command are only checked to be accepted: probe.sh does not wait for the
# initialization to finish (backscratcher runs it in the background after the handshake and stops it when
# standard input ends). Check sys_get_info session_env after connecting for its result.
#
# Options made only of letters, digits and _@%+=:,./- are passed as they are. Each run of consecutive
# options with other characters (spaces, quotes, $, \ and so on, or an empty option) is replaced in its
# place by one --args-b64 STRING, made by the local `backscratcher args encode`, so the values reach
# backscratcher intact whatever the login shells of the target and the hops are (cmd, PowerShell, sh,
# bash). The local backscratcher is the executable named by $BACKSCRATCHER_BRIDGE, else `backscratcher`
# on PATH; it is needed only when an option has such characters.
#
# Set BACKSCRATCHER_PROBE_INFO=1 to also call sys_get_info after tools/list and print the JSON-RPC response
# (to check the values the options produced). Without it the requests and the output are unchanged.
#
# Usage: probe.sh ROUTE REMOTE_PATH [BACKSCRATCHER_OPTIONS...]
set -eu
# shellcheck source=lib/posix.sh
. "$(cd "$(dirname "$0")" && pwd)/lib/posix.sh"

if [ -n "${BACKSCRATCHER_PROBE_QUOTE:-}" ]; then
	echo "probe.sh: BACKSCRATCHER_PROBE_QUOTE is no longer needed: option values are passed with --args-b64; unset it" >&2
	exit 2
fi

# plain_arg succeeds when the argument reaches the target unchanged without quoting in every shell.
plain_arg() {
	case $1 in
	'' | *[!A-Za-z0-9_@%+=:,./-]*) return 1 ;;
	esac
}

if [ $# -lt 2 ]; then
	echo "usage: $0 HOST[,HOST...] REMOTE_PATH [OPTIONS...]" >&2
	exit 2
fi
route=$1 path=$2
shift 2

bridge=
for a in "$@"; do
	plain_arg "$a" && continue
	bridge=${BACKSCRATCHER_BRIDGE:-}
	[ -n "$bridge" ] || bridge=$(command -v backscratcher 2>/dev/null || true)
	if [ -z "$bridge" ]; then
		echo "NG: an option needs --args-b64, but no local backscratcher was found (put backscratcher on PATH or set BACKSCRATCHER_BRIDGE to its path)." >&2
		exit 1
	fi
	break
done

# encoded prints " --args-b64 STRING" for the options in $group. $group holds references such as "${3}"
# to the positional parameters, so the values reach the encoder exactly (eval runs it in this scope).
# Git for Windows must not convert the arguments of the native backscratcher.exe as paths.
encoded() {
	case $1 in
	'' | *[!A-Za-z0-9_-]*)
		echo "NG: $bridge args encode failed." >&2
		exit 1
		;;
	esac
	printf ' --args-b64 %s' "$1"
}
args='' group='' n=0
for a in "$@"; do
	n=$((n + 1))
	if plain_arg "$a"; then
		if [ -n "$group" ]; then
			args="$args$(encoded "$(eval "MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL='*' \"\$bridge\" args encode -- $group" | tr -d '\r')")" || exit 1
			group=
		fi
		args="$args $a"
	else
		group="$group \"\${$n}\""
	fi
done
if [ -n "$group" ]; then
	args="$args$(encoded "$(eval "MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL='*' \"\$bridge\" args encode -- $group" | tr -d '\r')")" || exit 1
fi
dir=$(cd "$(dirname "$0")" && pwd)

init='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"backscratcher-probe","version":"1"}}}'
initialized='{"jsonrpc":"2.0","method":"notifications/initialized"}'
list='{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'
info='{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"sys_get_info","arguments":{}}}'
requests=$(printf '%s\n' "$init" "$initialized" "$list")
if [ "${BACKSCRATCHER_PROBE_INFO:-}" = 1 ]; then
	requests=$(printf '%s\n%s' "$requests" "$info")
fi

# mktemp creates the file with a name no other user can predict, so the redirection cannot follow a
# symbolic link planted in a shared temporary directory.
errfile=$(mktemp)
trap 'rm -f "$errfile"' EXIT
out=$(printf '%s\n' "$requests" |
	"$dir/remote.sh" "$route" "$path --mcp --finish-on-eof$args" 2>"$errfile" | tr -d '\r') || true
err=$(cat "$errfile" 2>/dev/null || true)

first=$(printf '%s\n' "$out" | head -n 1)
case $first in
'{"jsonrpc"'*) ;;
'')
	echo "NG: no response from backscratcher." >&2
	[ -n "$err" ] && printf 'stderr:\n%s\n' "$err" >&2
	exit 1
	;;
*)
	echo "NG: the first line is not JSON-RPC. The login shell of the host (or a hop) prints something:" >&2
	printf '%s\n' "$first" | head -c 300 >&2
	echo >&2
	exit 1
	;;
esac

server=$(printf '%s' "$first" | grep -oE '"serverInfo":\{[^}]*\}' || true)
tools=$(printf '%s\n' "$out" | grep '"id":2' | grep -oE '"name":"[a-z_]+"' | sed 's/"name":"//; s/"//' | tr '\n' ' ')
if [ -z "$tools" ]; then
	echo "NG: initialize succeeded but tools/list returned nothing." >&2
	[ -n "$err" ] && printf 'stderr:\n%s\n' "$err" >&2
	exit 1
fi
echo "OK: $server"
echo "tools: $tools"
if [ "${BACKSCRATCHER_PROBE_INFO:-}" = 1 ]; then
	infoline=$(printf '%s\n' "$out" | grep '^{"jsonrpc":"2.0","id":3,' | head -n 1 || true)
	if [ -z "$infoline" ]; then
		echo "NG: sys_get_info returned nothing." >&2
		[ -n "$err" ] && printf 'stderr:\n%s\n' "$err" >&2
		exit 1
	fi
	echo "sys_get_info:"
	printf '%s\n' "$infoline"
fi
