#!/bin/sh
# Offline test for the backscratcher-vscode-remote-ssh target scripts: without pgrep, pkill or ps they must stop
# with "command not found", not go on and report that VS Code is not running (every process check would find
# nothing). The scripts run with a PATH that holds only the few tools they need before the check.
# Usage: sh tests/require.test.sh   (Linux only; nothing is started or stopped)
set -eu
if [ "$(uname -s)" != Linux ]; then
	echo "skip: the target scripts are for Linux"
	exit 0
fi
SKILL=$(cd "$(dirname "$0")/.." && pwd)
SH=$(command -v sh)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/scripts" "$T/bin" "$T/home"
cp "$SKILL"/scripts/linux/*.sh "$T/scripts/"
for c in dirname sed id cat grep; do
	ln -s "$(command -v "$c")" "$T/bin/$c"
done
fails=0
for missing in pgrep pkill ps; do
	for c in pgrep pkill ps; do
		rm -f "$T/bin/$c"
		if [ "$c" != "$missing" ] && p=$(command -v "$c"); then ln -s "$p" "$T/bin/$c"; fi
	done
	for s in cleanup place status; do
		if out=$(PATH=$T/bin HOME=$T/home "$SH" "$T/scripts/$s.sh" 2>&1); then
			echo "FAIL $s.sh without $missing succeeded"
			fails=$((fails + 1))
		elif printf '%s\n' "$out" | grep -q "command not found: $missing"; then
			echo "ok   $s.sh without $missing stops with command not found"
		else
			echo "FAIL $s.sh without $missing: $out"
			fails=$((fails + 1))
		fi
	done
done
[ "$fails" -eq 0 ]