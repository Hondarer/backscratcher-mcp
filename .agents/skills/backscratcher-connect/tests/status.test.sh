#!/bin/sh
# Offline test for backscratcher-connect/scripts/status.sh: the versions of the local bridge, bin/VERSION and
# the target side by side. remote.sh is replaced by a stub that runs the command in a local shell, as the
# target would, and detect.sh by a stub that reports a Linux target.
# Usage: sh tests/status.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/scripts/lib" "$T/bin" "$T/target"
cp "$SKILL/scripts/status.sh" "$SKILL/scripts/ps.sh" "$SKILL/scripts/target.sh" "$T/scripts/"
cp "$SKILL/scripts/lib/posix.sh" "$T/scripts/lib/"
# shellcheck disable=SC2016 # the text is a script
printf '#!/bin/sh\nif [ -n "${STATUS_TEST_HOME:-}" ]; then cd "$STATUS_TEST_HOME" || exit 1; fi\nsh -c "$2"\n' >"$T/scripts/remote.sh"
printf '#!/bin/sh\necho linux-amd64\n' >"$T/scripts/detect.sh"
chmod +x "$T/scripts/status.sh" "$T/scripts/remote.sh" "$T/scripts/detect.sh"

# The target commands use sha256sum, which macOS does not have.
if ! command -v sha256sum >/dev/null 2>&1; then
	mkdir -p "$T/shim"
	printf '#!/bin/sh\nexec shasum -a 256 "$@"\n' >"$T/shim/sha256sum"
	chmod +x "$T/shim/sha256sum"
	PATH=$T/shim:$PATH
	export PATH
fi

fails=0
make_binary() { # make_binary FILE VERSION
	printf '#!/bin/sh\necho "backscratcher %s"\n' "$2" >"$1"
	chmod 755 "$1"
}
run() {
	BACKSCRATCHER_BRIDGE=$T/bridge sh "$T/scripts/status.sh" hop "$@" >"$T/out" 2>"$T/err"
}
expect() { # expect DESCRIPTION PATTERN
	if grep -q -e "$2" "$T/out"; then echo "ok   $1"; else
		echo "FAIL $1"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); fi
}

dest=$T/target/backscratcher
make_binary "$T/bin/backscratcher-linux-amd64" v1
echo v1 >"$T/bin/VERSION"
make_binary "$T/bridge" v1
cp "$T/bin/backscratcher-linux-amd64" "$dest"

# 1. Everything matches.
run "$dest" || { echo "FAIL status exit"; fails=$((fails + 1)); }
expect "the local bridge version is shown" "^local bridge: $T/bridge (version v1)"
expect "bin/VERSION is shown" '^skill bin/VERSION: v1 '
expect "the target's reported version is shown" "^target: $dest (version v1, sha256 "
expect "equal versions are consistent" '^status: consistent$'

# 2. The target is behind the skill and the bridge.
make_binary "$T/bin/backscratcher-linux-amd64" v2
echo v2 >"$T/bin/VERSION"
make_binary "$T/bridge" v2
run "$dest" || { echo "FAIL status exit"; fails=$((fails + 1)); }
expect "a target behind is reported" '^status: differs: target v1, bin/VERSION v2; local bridge v2, target v1; the target binary is not the one in bin/'

# 3. The same version with another content is reported too.
make_binary "$T/bin/backscratcher-linux-amd64" v1
echo v1 >"$T/bin/VERSION"
make_binary "$T/bridge" v1
printf '#!/bin/sh\necho "backscratcher v1"\n# other\n' >"$dest"
run "$dest" || { echo "FAIL status exit"; fails=$((fails + 1)); }
expect "another binary of the same version is reported" '^status: differs: the target binary is not the one in bin/'

# 4. Without a local bridge the rest is still shown.
cp "$T/bin/backscratcher-linux-amd64" "$dest"
if BACKSCRATCHER_BRIDGE=$T/none PATH=/usr/bin:/bin sh "$T/scripts/status.sh" hop "$dest" >"$T/out" 2>"$T/err"; then
	expect "a missing bridge is reported" '^local bridge: not found'
	expect "the rest is consistent" '^status: consistent$'
else
	echo "FAIL status without a bridge"; fails=$((fails + 1))
fi

# 5. Not installed is a failure.
rm -f "$dest"
if run "$dest"; then echo "FAIL a missing binary was reported as a success"; fails=$((fails + 1)); else echo "ok   a missing binary is a failure"; fi
expect "the output says it is not installed" '^target: not installed'

# 6. A path with special characters is never sent.
if run "$T/x;touch $T/injected"; then echo "FAIL the path was accepted"; fails=$((fails + 1)); else echo "ok   the path is rejected"; fi
[ ! -e "$T/injected" ] || { echo "FAIL a command in a rejected path ran"; fails=$((fails + 1)); }

run_home() { ( STATUS_TEST_HOME=$T/home; export STATUS_TEST_HOME; run "$@" ); }
# 7. --persistent looks only at .local/bin/backscratcher (relative to the login directory, here $T/home); a
# binary at another default location is not reported, and REMOTE_PATH wins.
mkdir -p "$T/home/.local/bin"
cp "$T/bin/backscratcher-linux-amd64" "$T/home/.local/bin/backscratcher"
if run_home --persistent && expect "--persistent finds .local/bin/backscratcher" '^target: .local/bin/backscratcher (version v1'; then
	expect "--persistent reports it as consistent" '^status: consistent$'
else
	echo "FAIL status --persistent"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1))
fi
rm -f "$T/home/.local/bin/backscratcher"
if run_home --persistent; then echo "FAIL --persistent found nothing but succeeded"; fails=$((fails + 1)); else echo "ok   --persistent without an installed binary is a failure"; fi
expect "the looked-at location is only the persistent one" 'looked at: .local/bin/backscratcher)'
cp "$T/bin/backscratcher-linux-amd64" "$dest"
if run_home --persistent "$dest"; then expect "REMOTE_PATH wins over --persistent" "^target: $dest "; else
	echo "FAIL status --persistent REMOTE_PATH"; fails=$((fails + 1)); fi
[ "$fails" -eq 0 ]
