#!/bin/sh
# Launches `backscratcher --mcp` on the target over the route (see remote.sh) and verifies JSON-RPC responses
# for initialize and tools/list. --finish-on-eof makes backscratcher answer both before it exits at the end of
# standard input, so no fixed wait is needed.
#
# Startup options such as --init-command are only checked to be accepted: probe.sh does not wait for the
# initialization to finish (backscratcher runs it in the background after the handshake and stops it when
# standard input ends). Check sys_get_info session_env after connecting for its result.
#
# Each option is quoted for the shell that runs the command on the target, so values with spaces or quotes
# reach backscratcher intact. Set BACKSCRATCHER_PROBE_QUOTE to posix (default; sh, bash), cmd or powershell to
# match the login shell of a Windows target.
#
# Set BACKSCRATCHER_PROBE_INFO=1 to also call sys_get_info after tools/list and print the JSON-RPC response
# (to check the values the options produced). Without it the requests and the output are unchanged.
#
# Usage: probe.sh ROUTE REMOTE_PATH [BACKSCRATCHER_OPTIONS...]
set -eu
# shellcheck source=lib/posix.sh
. "$(cd "$(dirname "$0")" && pwd)/lib/posix.sh"

# quote_arg prints one argument quoted for the target shell. Plain words are left as they are.
quote_arg() {
	case $1 in
	'' | *[!A-Za-z0-9_@%+=:,./-]*) ;;
	*)
		printf '%s' "$1"
		return
		;;
	esac
	case ${BACKSCRATCHER_PROBE_QUOTE:-posix} in
	posix) sh_quote "$1" ;;
	powershell) printf "'%s'" "$(printf '%s' "$1" | sed "s/'/''/g")" ;;
	cmd) printf '"%s"' "$(printf '%s' "$1" | sed 's/"/\\"/g')" ;;
	*)
		echo "probe.sh: BACKSCRATCHER_PROBE_QUOTE must be posix, cmd or powershell" >&2
		exit 2
		;;
	esac
}

if [ $# -lt 2 ]; then
	echo "usage: $0 HOST[,HOST...] REMOTE_PATH [OPTIONS...]" >&2
	exit 2
fi
route=$1 path=$2
shift 2
args=
for a in "$@"; do
	args="$args $(quote_arg "$a")"
done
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
