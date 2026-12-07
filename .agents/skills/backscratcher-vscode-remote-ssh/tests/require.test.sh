#!/bin/sh
# Offline test for the backscratcher-vscode-remote-ssh target scripts: status.sh without ps must stop with
# "command not found", not go on and report that VS Code is not running. The process checks read /proc and
# need no procps, so cleanup.sh and place.sh must not ask for pgrep, pkill or ps. The scripts run with a PATH
# that holds only the few tools they need before the check.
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
mkdir -p "$T/scripts/linux" "$T/scripts/lib" "$T/bin" "$T/home"
cp "$SKILL"/scripts/linux/*.sh "$T/scripts/linux/"
cp "$SKILL"/scripts/lib/*.sh "$T/scripts/lib/"
for c in dirname sed id cat grep; do
	ln -s "$(command -v "$c")" "$T/bin/$c"
done
fails=0
out=$(PATH=$T/bin HOME=$T/home "$SH" "$T/scripts/linux/status.sh" 2>&1) && st=0 || st=$?
if [ "$st" -ne 0 ] && printf '%s\n' "$out" | grep -q "command not found: ps"; then
	echo "ok   status.sh without ps stops with command not found"
else
	echo "FAIL status.sh without ps: $out"
	fails=$((fails + 1))
fi
# place.sh and cleanup.sh must get past the process-tool check without pgrep, pkill and ps; they then stop
# at their own checks (no DIST_DIR here, so place.sh reports its usage error).
out=$(PATH=$T/bin HOME=$T/home "$SH" "$T/scripts/linux/place.sh" 2>&1) || true
if printf '%s\n' "$out" | grep -q "command not found: \(pgrep\|pkill\|ps\)"; then
	echo "FAIL place.sh asks for procps: $out"
	fails=$((fails + 1))
else
	echo "ok   place.sh needs no procps"
fi
[ "$fails" -eq 0 ]
