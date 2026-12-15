#!/bin/sh
# Removes what deploy.sh placed on the target: the binary, its .new file, and on Linux the remote DNS adapter
# (libbackscratcher_dns.so and its .new file) beside it. The directory is removed too when it is empty and
# its name starts with "backscratcher" (so ~/.local/bin stays). The target's VERSION is not a file that
# deploy.sh creates, so none is removed.
# With --purge, the user's data is removed as well: the audit log files (audit*.log in
# ${XDG_STATE_HOME:-~/.local/state}/backscratcher on Linux, %LOCALAPPDATA%\backscratcher on Windows) and the
# session state of `backscratcher session` (the sessions directory). Log files that --log-file put
# elsewhere are not touched.
#
# Usage: uninstall.sh [--purge] [--persistent] ROUTE [REMOTE_PATH]   (ROUTE as in remote.sh)
#   REMOTE_PATH  the path given to deploy.sh (same character rules). Without it, both default locations that
#                deploy.sh tries are cleaned.
#   --persistent Clean only the second default location (the one that deploy.sh --persistent uses).
#                Has no effect when REMOTE_PATH is given.
# A file at REMOTE_PATH is removed only if its name starts with "backscratcher" or it reports
# "backscratcher <version>" for --version. Prints one "removed:", "failed:" or "kept" line per item.
# Exit status: 0 when nothing failed (also when nothing was found), 1 when a removal failed.
set -eu

purge=0
for a; do
	case $a in
	--purge) purge=1 ;;
	esac
done
persistent=0
for a; do
	case $a in
	--persistent) persistent=1 ;;
	esac
done
# Drop --purge and --persistent from the arguments.
n=$#
while [ "$n" -gt 0 ]; do
	a=$1
	shift
	n=$((n - 1))
	[ "$a" = --purge ] || [ "$a" = --persistent ] || set -- "$@" "$a"
done
if [ $# -lt 1 ] || [ $# -gt 2 ]; then
	echo "usage: $0 [--purge] [--persistent] HOST[,HOST...] [REMOTE_PATH]" >&2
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

detected=$(detect_os "$route") || {
	echo "could not detect the OS of the target of $route" >&2
	exit 1
}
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
linux_body='rc=0
if [ "$purge" = 1 ]; then
	s=${XDG_STATE_HOME:-$HOME/.local/state}/backscratcher
	for f in "$s"/audit*.log; do
		[ -f "$f" ] || continue
		if rm -f "$f"; then echo "removed: $f"; else echo "failed: $f"; rc=1; fi
	done
	rmdir "$s" 2>/dev/null && echo "removed: $s"
	for r in "${XDG_RUNTIME_DIR:+$XDG_RUNTIME_DIR/backscratcher}" "${TMPDIR:-/tmp}/backscratcher-$(id -u)"; do
		[ -n "$r" ] && [ -d "$r/sessions" ] || continue
		if rm -rf "$r/sessions"; then echo "removed: $r/sessions"; else echo "failed: $r/sessions"; rc=1; fi
		rmdir "$r" 2>/dev/null && echo "removed: $r"
	done
fi
for p; do
	d=$(dirname "$p")
	for f in "$p" "$p.new" "$d/libbackscratcher_dns.so" "$d/libbackscratcher_dns.so.new"; do
		[ -e "$f" ] || [ -L "$f" ] || continue
		if [ "$f" = "$p" ]; then
			case $(basename "$p") in
			backscratcher*) ;;
			*) case $("$p" --version 2>&1) in
				"backscratcher "*) ;;
				*) echo "kept (not a backscratcher binary): $f"; continue ;;
				esac ;;
			esac
		fi
		if rm -f "$f"; then echo "removed: $f"; else echo "failed: $f"; rc=1; fi
	done
	case $(basename "$d") in
	backscratcher*) rmdir "$d" 2>/dev/null && echo "removed: $d" ;;
	esac
done
exit $rc'

# The single-quoted text is PowerShell for the target: $ must reach it unexpanded.
# shellcheck disable=SC2016
windows_body='$rc = 0
function Remove-Item1($f) {
	if (-not (Test-Path -LiteralPath $f)) { return }
	try { Remove-Item -Force -LiteralPath $f -ErrorAction Stop; "removed: $f" } catch { "failed: $f ($($_.Exception.Message))"; $script:rc = 1 }
}
if ($purge) {
	$s = Join-Path $env:LOCALAPPDATA "backscratcher"
	if (Test-Path -LiteralPath $s) {
		foreach ($f in Get-ChildItem -LiteralPath $s -Filter "audit*.log" -File) { Remove-Item1 $f.FullName }
		$ss = Join-Path $s "sessions"
		if (Test-Path -LiteralPath $ss) {
			try { Remove-Item -Recurse -Force -LiteralPath $ss -ErrorAction Stop; "removed: $ss" } catch { "failed: $ss ($($_.Exception.Message))"; $rc = 1 }
		}
		if (-not (Get-ChildItem -Force -LiteralPath $s)) { try { Remove-Item -LiteralPath $s -ErrorAction Stop; Write-Output "removed: $s" } catch { "failed: $s ($($_.Exception.Message))"; $rc = 1 } }
	}
}
foreach ($p in $paths) {
	$d = Split-Path $p
	if ((Test-Path -LiteralPath $p) -and ((Split-Path -Leaf $p) -notlike "backscratcher*")) {
		$v = (& $p --version 2>&1 | Out-String)
		if ($v -notmatch "^backscratcher ") { "kept (not a backscratcher binary): $p"; continue }
	}
	Remove-Item1 $p
	Remove-Item1 ($p + ".new")
	if ((Split-Path -Leaf $d) -like "backscratcher*" -and (Test-Path -LiteralPath $d) -and -not (Get-ChildItem -Force -LiteralPath $d)) {
		try { Remove-Item -LiteralPath $d -ErrorAction Stop; Write-Output "removed: $d" } catch { "failed: $d ($($_.Exception.Message))"; $rc = 1 }
	}
}
exit $rc'

case $os in
linux)
	# shellcheck disable=SC2086 # paths hold only characters checked by safe_path and no spaces
	cmd=$(printf 'purge=%s\nset -- %s\n%s' "$purge" "$paths" "$linux_body")
	;;
windows)
	list=
	for p in $paths; do
		list="$list${list:+, }'$p'"
	done
	# shellcheck disable=SC2016 # PowerShell text
	if [ "$purge" = 1 ]; then pv='$true'; else pv='$false'; fi
	# shellcheck disable=SC2016 # PowerShell text
	cmd=$(ps_encode "$(printf '$purge = %s\n$paths = @(%s)\n%s' "$pv" "$list" "$windows_body")")
	;;
esac

rc=0
out=$("$dir/remote.sh" "$route" "$cmd" </dev/null 2>&1) || rc=$?
printf '%s\n' "$out" | tr -d '\r' | sed '/^$/d'
if ! printf '%s\n' "$out" | grep -q '^\(removed\|failed\|kept\)'; then
	echo "nothing to remove: no backscratcher files at $paths"
fi
exit "$rc"
