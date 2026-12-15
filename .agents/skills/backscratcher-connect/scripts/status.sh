#!/bin/sh
# Shows the versions of backscratcher side by side and says whether they differ:
#   - the local bridge: the executable named by $BACKSCRATCHER_BRIDGE, else `backscratcher` on PATH
#   - this skill: bin/VERSION, and the SHA-256 of the bin/ executable for the target's platform
#   - the target: the version that the installed binary reports with --version, and its SHA-256
# Changes nothing on the target.
#
# Usage: status.sh [--persistent] ROUTE [REMOTE_PATH]   (ROUTE as in remote.sh)
#   REMOTE_PATH  the path given to deploy.sh. Without it, the default locations of deploy.sh are tried in
#                order and the first installed binary is reported.
#   --persistent Look only at the second default location (the one that deploy.sh --persistent uses).
#                Has no effect when REMOTE_PATH is given.
# Prints "key: value" lines, and a final "status:" line that is "consistent" or "differs: <what>".
# Exit status: 0 when the target binary was found and ran (also when versions differ), 1 when it is not
# installed or does not run, 2 for a usage error.
set -eu

persistent=0
for a; do
	case $a in
	--persistent) persistent=1 ;;
	esac
done
# Drop --persistent from the arguments.
n=$#
while [ "$n" -gt 0 ]; do
	a=$1
	shift
	n=$((n - 1))
	[ "$a" = --persistent ] || set -- "$@" "$a"
done
if [ $# -lt 1 ] || [ $# -gt 2 ]; then
	echo "usage: $0 [--persistent] HOST[,HOST...] [REMOTE_PATH]" >&2
	exit 2
fi
route=$1
dir=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=ps.sh
. "$dir/ps.sh"
# shellcheck source=lib/posix.sh
. "$dir/lib/posix.sh"
# shellcheck source=target.sh
. "$dir/target.sh"
bin=$(cd "$dir/.." && pwd)/bin

detected=$(detect_os "$route") || {
	echo "could not detect the OS of the target of $route" >&2
	exit 1
}
type=${detected%% *}
os=${detected#* }

if [ $# -eq 2 ]; then
	safe_path "$os" "$2" || {
		echo "invalid path $2: it may contain only letters, digits and $(path_chars "$os"), and must not start with -" >&2
		exit 2
	}
	paths=$2
else
	default_paths "$route" "$os" "$persistent" || exit 1
	paths=
	for c in $default_list; do
		if safe_path "$os" "$c"; then
			paths="$paths${paths:+ }$c"
		else
			echo "skipped $c: the path may contain only letters, digits and $(path_chars "$os"), and must not start with -" >&2
		fi
	done
	[ -n "$paths" ] || exit 1
fi

# The single-quoted text is a command for the target: $ must reach the target unexpanded.
# shellcheck disable=SC2016
linux_body='for p; do
	[ -f "$p" ] || continue
	echo "path=$p"
	echo "version=$("$p" --version 2>&1 | head -n 1)"
	if command -v sha256sum >/dev/null 2>&1; then echo "sha256=$(sha256sum "$p" | cut -d" " -f1)"; fi
	if [ -f "$(dirname "$p")/libbackscratcher_dns.so" ]; then echo "adapter=yes"; else echo "adapter=no"; fi
	exit 0
done
echo notfound'
# shellcheck disable=SC2016
windows_body='foreach ($p in $paths) {
	if (-not (Test-Path -LiteralPath $p -PathType Leaf)) { continue }
	"path=$p"
	"version=" + ((& $p --version 2>&1 | Out-String).Trim() -split "`n")[0].Trim()
	"sha256=" + (Get-FileHash -LiteralPath $p).Hash
	exit 0
}
"notfound"'

case $os in
linux)
	# shellcheck disable=SC2086 # paths hold only characters checked by safe_path and no spaces
	cmd=$(printf 'set -- %s\n%s' "$paths" "$linux_body")
	;;
windows)
	list=
	for p in $paths; do
		list="$list${list:+, }'$p'"
	done
	# shellcheck disable=SC2016 # PowerShell variable
	cmd=$(ps_encode "$(printf '$paths = @(%s)\n%s' "$list" "$windows_body")")
	;;
esac

if ! out=$("$dir/remote.sh" "$route" "$cmd" </dev/null 2>&1); then
	echo "could not run a command on the target of $route: $(printf '%s' "$out" | tail -n 1)" >&2
	exit 1
fi
out=$(printf '%s\n' "$out" | tr -d '\r')
field() { printf '%s\n' "$out" | sed -n "s/^$1=//p" | head -n 1; }

# The local bridge.
bridge=${BACKSCRATCHER_BRIDGE:-}
[ -n "$bridge" ] || bridge=$(command -v backscratcher 2>/dev/null || true)
bridge_version=
if [ -n "$bridge" ] && bridge_out=$("$bridge" --version 2>&1); then
	bridge_version=$(version_of "$bridge_out")
fi

# This skill.
skill_version=$(cat "$bin/VERSION" 2>/dev/null || echo unknown)
case $os in
windows) file=$bin/backscratcher-$type.exe ;;
*) file=$bin/backscratcher-$type ;;
esac
skill_sum=
[ ! -f "$file" ] || skill_sum=$(sha256_of "$file")

echo "route: $route ($type)"
if [ -n "$bridge_version" ]; then
	echo "local bridge: $bridge (version $bridge_version)"
else
	echo "local bridge: not found (put backscratcher on PATH or set BACKSCRATCHER_BRIDGE to its path)"
fi
echo "skill bin/VERSION: $skill_version${skill_sum:+ (bin/$(basename "$file") sha256 $skill_sum)}"

if [ -z "$out" ] || [ "$(field path)" = "" ]; then
	echo "target: not installed (looked at: $paths)"
	echo "status: differs: backscratcher is not installed on the target"
	exit 1
fi
target_path=$(field path)
target_version=$(version_of "$(field version)")
target_sum=$(field sha256 | tr 'A-F' 'a-f')
echo "target: $target_path (version ${target_version:-unknown}${target_sum:+, sha256 $target_sum})"
if [ "$os" = linux ]; then
	if [ "$(field adapter)" = yes ]; then
		echo "dns adapter: $(dirname "$target_path")/libbackscratcher_dns.so"
	else
		echo "dns adapter: none beside the binary"
	fi
fi
if [ -z "$target_version" ]; then
	echo "status: differs: the binary on the target does not run (output: $(field version))"
	exit 1
fi

diff=
[ "$target_version" = "$skill_version" ] || diff="$diff${diff:+; }target $target_version, bin/VERSION $skill_version"
if [ -n "$bridge_version" ] && [ "$bridge_version" != "$target_version" ]; then
	diff="$diff${diff:+; }local bridge $bridge_version, target $target_version"
fi
if [ -n "$skill_sum" ] && [ -n "$target_sum" ] && [ "$skill_sum" != "$target_sum" ]; then
	diff="$diff${diff:+; }the target binary is not the one in bin/ (SHA-256)"
fi
if [ -n "$diff" ]; then
	echo "status: differs: $diff"
else
	echo "status: consistent"
fi
