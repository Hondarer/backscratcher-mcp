#!/bin/sh
# Offline test for backscratcher-connect/scripts/uninstall.sh: what is removed with and without --purge.
# remote.sh is replaced by a stub that runs the command in a local shell, as the target would, and detect.sh
# by a stub that reports a Linux target.
# Usage: sh tests/uninstall.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/scripts/lib"
cp "$SKILL/scripts/uninstall.sh" "$SKILL/scripts/ps.sh" "$SKILL/scripts/target.sh" "$T/scripts/"
cp "$SKILL/scripts/lib/posix.sh" "$T/scripts/lib/"
# shellcheck disable=SC2016 # the text is a script
printf '#!/bin/sh\nif [ -n "${UNINSTALL_TEST_HOME:-}" ]; then cd "$UNINSTALL_TEST_HOME" || exit 1; fi\nsh -c "$2"\n' >"$T/scripts/remote.sh"
printf '#!/bin/sh\necho linux-amd64\n' >"$T/scripts/detect.sh"
chmod +x "$T/scripts/uninstall.sh" "$T/scripts/remote.sh" "$T/scripts/detect.sh"

fails=0
check() { # check DESCRIPTION CONDITION-COMMAND...
	d=$1
	shift
	if "$@"; then echo "ok   $d"; else echo "FAIL $d"; fails=$((fails + 1)); fi
}
present() { [ -e "$1" ]; }
absent() { [ ! -e "$1" ]; }
has() { grep -q -e "$1" "$T/out"; }

# The files that deploy.sh places, a log and a session that belong to the user, and files that must stay.
home=$T/home
state=$home/state
runtime=$T/runtime
inst=$T/target/backscratcher-1000
setup() {
	rm -rf "$T/target" "$home" "$runtime"
	mkdir -p "$inst" "$state/backscratcher" "$runtime/backscratcher/sessions" "$T/target/bin"
	printf '#!/bin/sh\necho "backscratcher v1"\n' >"$inst/backscratcher"
	chmod 755 "$inst/backscratcher"
	: >"$inst/backscratcher.new"
	: >"$inst/libbackscratcher_dns.so"
	: >"$inst/libbackscratcher_dns.so.new"
	: >"$state/backscratcher/audit.log"
	: >"$state/backscratcher/audit-2026-12-06.log"
	: >"$runtime/backscratcher/sessions/s1.json"
	: >"$state/backscratcher/other.txt"
}
run() { # run ARGS...
	HOME=$home XDG_STATE_HOME=$state XDG_RUNTIME_DIR=$runtime sh "$T/scripts/uninstall.sh" "$@" >"$T/out" 2>"$T/err"
}

# 1. Without --purge only the deployed files go, and the directory that is then empty.
setup
if run hop "$inst/backscratcher"; then echo "ok   uninstall succeeds"; else echo "FAIL uninstall"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); fi
check "the binary is removed" absent "$inst/backscratcher"
check "the .new file is removed" absent "$inst/backscratcher.new"
check "the DNS adapter is removed" absent "$inst/libbackscratcher_dns.so"
check "the adapter .new file is removed" absent "$inst/libbackscratcher_dns.so.new"
check "the empty installation directory is removed" absent "$inst"
check "the audit log stays" present "$state/backscratcher/audit.log"
check "the session state stays" present "$runtime/backscratcher/sessions/s1.json"
check "the output lists the removals" has "^removed: $inst/backscratcher\$"

# 2. --purge also removes the audit logs and the session state, but not other files.
setup
run --purge hop "$inst/backscratcher" || { echo "FAIL uninstall --purge"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); }
check "--purge removes the audit log" absent "$state/backscratcher/audit.log"
check "--purge removes the dated audit log" absent "$state/backscratcher/audit-2026-12-06.log"
check "--purge removes the session state" absent "$runtime/backscratcher/sessions"
check "--purge removes the empty runtime directory" absent "$runtime/backscratcher"
check "--purge keeps an unrelated file" present "$state/backscratcher/other.txt"
check "--purge removes the binary" absent "$inst/backscratcher"
setup
run hop --purge "$inst/backscratcher" || fails=$((fails + 1))
check "--purge may follow ROUTE" absent "$state/backscratcher/audit.log"

# 3. A directory that is not named for backscratcher stays, as does an unrelated file in it.
setup
mkdir -p "$T/target/bin"
cp "$inst/backscratcher" "$T/target/bin/backscratcher"
: >"$T/target/bin/other"
run hop "$T/target/bin/backscratcher" || fails=$((fails + 1))
check "a shared directory stays" present "$T/target/bin"
check "an unrelated file in it stays" present "$T/target/bin/other"
check "the binary there is removed" absent "$T/target/bin/backscratcher"

# 4. A file at the path that is not backscratcher is kept.
setup
printf '#!/bin/sh\necho other\n' >"$T/target/bin/tool"
chmod 755 "$T/target/bin/tool"
run hop "$T/target/bin/tool" || fails=$((fails + 1))
check "a program that is not backscratcher stays" present "$T/target/bin/tool"
check "the output says it was kept" has '^kept (not a backscratcher binary)'

# 5. Nothing found is reported, not an error.
rm -rf "$T/target"
if run hop "$T/target/backscratcher-9/backscratcher" && has '^nothing to remove'; then echo "ok   nothing to remove is reported"; else
	echo "FAIL nothing to remove"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); fi

# 6. A path with special characters or a leading - is never sent.
for bad in "$T/x;touch $T/injected" '-rf' "$T/a b"; do
	if run hop "$bad"; then echo "FAIL the path was accepted: $bad"; fails=$((fails + 1)); else echo "ok   the path is rejected: $bad"; fi
done
check "no command in a rejected path ran" absent "$T/injected"

# 7. --persistent cleans only .local/bin/backscratcher (relative to the login directory, here $T/home), also
# together with --purge and before ROUTE; REMOTE_PATH wins. (Without it the other default location,
# /tmp/backscratcher-<uid>, is cleaned as well, which a test must not touch.)
setup
mkdir -p "$home/.local/bin"
cp "$inst/backscratcher" "$home/.local/bin/backscratcher"
: >"$home/.local/bin/libbackscratcher_dns.so"
: >"$home/.local/bin/other"
run_home() { ( UNINSTALL_TEST_HOME=$home; export UNINSTALL_TEST_HOME; run "$@" ); }
run_home --persistent --purge hop || { echo "FAIL uninstall --persistent"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); }
check "--persistent removes the binary" absent "$home/.local/bin/backscratcher"
check "--persistent removes the DNS adapter" absent "$home/.local/bin/libbackscratcher_dns.so"
check "--persistent keeps the shared directory" present "$home/.local/bin/other"
check "--persistent with --purge removes the audit log" absent "$state/backscratcher/audit.log"
check "the output lists the removal" has '^removed: .local/bin/backscratcher$'
setup
mkdir -p "$home/.local/bin"
cp "$inst/backscratcher" "$home/.local/bin/backscratcher"
run_home hop --persistent "$inst/backscratcher" || fails=$((fails + 1))
check "REMOTE_PATH wins over --persistent" absent "$inst/backscratcher"
check "the persistent location is then left alone" present "$home/.local/bin/backscratcher"
[ "$fails" -eq 0 ]
