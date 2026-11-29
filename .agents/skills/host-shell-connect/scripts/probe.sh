#!/bin/sh
# Launches `host-shell --mcp` on the target over the route (see remote.sh) and verifies JSON-RPC responses
# for initialize and tools/list. --finish-on-eof makes host-shell answer both before it exits at the end of
# standard input, so no fixed wait is needed.
#
# Startup options such as --init-command are only checked to be accepted: probe.sh does not wait for the
# initialization to finish (host-shell runs it in the background after the handshake and stops it when
# standard input ends). Check sys_get_info session_env after connecting for its result.
#
# Each option is quoted for the shell that runs the command on the target, so values with spaces or quotes
# reach host-shell intact. Set HOST_SHELL_PROBE_QUOTE to posix (default; sh, bash), cmd or powershell to
# match the login shell of a Windows target.
#
# Usage: probe.sh ROUTE REMOTE_PATH [HOST_SHELL_OPTIONS...]
set -eu

# quote_arg prints one argument quoted for the target shell. Plain words are left as they are.
quote_arg() {
	case $1 in
	'' | *[!A-Za-z0-9_@%+=:,./-]*) ;;
	*)
		printf '%s' "$1"
		return
		;;
	esac
	case ${HOST_SHELL_PROBE_QUOTE:-posix} in
	posix) printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\\\\''/g")" ;;
	powershell) printf "'%s'" "$(printf '%s' "$1" | sed "s/'/''/g")" ;;
	cmd) printf '"%s"' "$(printf '%s' "$1" | sed 's/"/\\"/g')" ;;
	*)
		echo "probe.sh: HOST_SHELL_PROBE_QUOTE must be posix, cmd or powershell" >&2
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

init='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"host-shell-probe","version":"1"}}}'
initialized='{"jsonrpc":"2.0","method":"notifications/initialized"}'
list='{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'

out=$(printf '%s\n' "$init" "$initialized" "$list" |
	"$dir/remote.sh" "$route" "$path --mcp --finish-on-eof$args" 2>"${TMPDIR:-/tmp}/host-shell-probe.$$" | tr -d '\r') || true
err=$(cat "${TMPDIR:-/tmp}/host-shell-probe.$$" 2>/dev/null || true)
rm -f "${TMPDIR:-/tmp}/host-shell-probe.$$"

first=$(printf '%s\n' "$out" | head -n 1)
case $first in
'{"jsonrpc"'*) ;;
'')
	echo "NG: no response from host-shell." >&2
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
