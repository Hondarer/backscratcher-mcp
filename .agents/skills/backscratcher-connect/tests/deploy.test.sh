#!/bin/sh
# Offline test for backscratcher-connect/scripts/deploy.sh: a transfer that is cut off must not replace a
# working binary. remote.sh is replaced by a stub that runs the command in a local shell, as the target would,
# and can cut the uploaded stream short.
# Usage: sh tests/deploy.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/scripts/lib" "$T/bin" "$T/target"
chmod 700 "$T/target"
cp "$SKILL/scripts/deploy.sh" "$SKILL/scripts/ps.sh" "$SKILL/scripts/target.sh" "$T/scripts/"
cp "$SKILL/scripts/lib/posix.sh" "$T/scripts/lib/"
cat >"$T/scripts/remote.sh" <<'EOF'
#!/bin/sh
# Runs the command here. With DEPLOY_TEST_CUT set, the upload (the command that says "writing") gets only
# that many bytes of its standard input, as when a connection breaks. With DEPLOY_TEST_HOME set, it runs in that
# directory, which plays the part of the login directory for relative paths. With DEPLOY_TEST_CALLS set to a file, it
# adds one line per call.
if [ -n "${DEPLOY_TEST_CALLS:-}" ]; then echo call >>"$DEPLOY_TEST_CALLS"; fi
if [ -n "${DEPLOY_TEST_HOME:-}" ]; then cd "$DEPLOY_TEST_HOME" || exit 1; fi
if [ -n "${DEPLOY_TEST_CUT:-}" ] && printf '%s' "$2" | grep -q 'echo writing'; then
	head -c "$DEPLOY_TEST_CUT" | sh -c "$2"
else
	sh -c "$2"
fi
EOF
chmod +x "$T/scripts/deploy.sh" "$T/scripts/remote.sh"
echo test >"$T/bin/VERSION"

# The commands that the script sends run in a local shell here and use sha256sum, which macOS does not have.
if ! command -v sha256sum >/dev/null 2>&1; then
	mkdir -p "$T/shim"
	printf '#!/bin/sh\nexec shasum -a 256 "$@"\n' >"$T/shim/sha256sum"
	chmod +x "$T/shim/sha256sum"
	PATH=$T/shim:$PATH
	export PATH
fi

# make_binary FILE TAG writes a runnable "backscratcher" of a few KiB whose content depends on TAG.
make_binary() {
	{
		printf '#!/bin/sh\necho "backscratcher %s"\nexit 0\n' "$2"
		i=0
		while [ "$i" -lt 200 ]; do
			printf '# padding %s %s xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx\n' "$2" "$i"
			i=$((i + 1))
		done
	} >"$1"
	chmod 755 "$1"
}
dest=$T/target/backscratcher
fails=0
check() { # check DESCRIPTION CONDITION-COMMAND...
	d=$1
	shift
	if "$@"; then
		echo "ok   $d"
	else
		echo "FAIL $d"
		fails=$((fails + 1))
	fi
}
same() { cmp -s "$1" "$2"; }
absent() { [ ! -e "$1" ]; }
run() { sh "$T/scripts/deploy.sh" hop linux-amd64 "$dest" >"$T/out" 2>"$T/err"; }

# 1. A first deployment.
make_binary "$T/bin/backscratcher-linux-amd64" v1
if run; then check "first deployment installs the binary" same "$T/bin/backscratcher-linux-amd64" "$dest"; else
	echo "FAIL first deployment"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); fi
check "no .new file is left" absent "$dest.new"

# The result line shows the version that the target's binary reports (v1), not bin/VERSION (test).
if grep -q "^deployed: $dest (version v1, sha256 " "$T/out" && grep -q 'version differs: bin/VERSION is test, the binary on the target reports v1' "$T/err"; then
	echo "ok   the result shows the version of the binary on the target"
else
	echo "FAIL the result does not show the target's version"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1))
fi

# 2. Running it again changes nothing.
if run && grep -q 'up to date' "$T/out"; then echo "ok   an identical binary is not sent again"; else
	echo "FAIL second run"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); fi

# 3. A new version whose transfer is cut off must leave the working binary in place.
cp "$dest" "$T/v1.copy"
make_binary "$T/bin/backscratcher-linux-amd64" v2
# (A subshell: an assignment before a function call may stay in effect afterwards in some shells.)
if ( DEPLOY_TEST_CUT=500; export DEPLOY_TEST_CUT; run ); then
	echo "FAIL a cut-off transfer was reported as a success"; fails=$((fails + 1))
else
	echo "ok   a cut-off transfer is reported as a failure"
fi
check "the working binary was not replaced" same "$T/v1.copy" "$dest"
check "the partial .new file is removed" absent "$dest.new"
check "the working binary still runs" sh -c "[ \"\$($dest --version)\" = 'backscratcher v1' ]"

# 4. The same new version without the cut goes through.
if run; then check "the new version replaces the old one" same "$T/bin/backscratcher-linux-amd64" "$dest"; else
	echo "FAIL deployment of the new version"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); fi

# 5. A cut-off first deployment leaves nothing behind, not even the directory this run made. (The script makes
# the directory with mkdir -m 700, which some shells on Windows cannot apply.)
if mkdir -m 700 "$T/mode-probe" 2>/dev/null; then
	rm -rf "$T/target"
	mkdir -p "$T/target"
	chmod 700 "$T/target"
	dest2=$T/target/sub/backscratcher
	if DEPLOY_TEST_CUT=500 sh "$T/scripts/deploy.sh" hop linux-amd64 "$dest2" >"$T/out" 2>"$T/err"; then
		echo "FAIL a cut-off first deployment was reported as a success"; fails=$((fails + 1))
	else
		echo "ok   a cut-off first deployment is reported as a failure"
	fi
	check "no binary after a cut-off first deployment" absent "$dest2"
	check "no .new file after a cut-off first deployment" absent "$dest2.new"
	check "the directory made by the run is removed" absent "$T/target/sub"
else
	echo "skip a cut-off first deployment: mkdir -m 700 is not supported by this shell"
fi

# 6. A path with characters that a shell treats specially, or one that starts with -, is never sent.
for bad in "$T/target/x;touch $T/injected" "$T/target/\$(touch $T/injected)" "$T/tar get/rh" "-rf" "$T/target/a\\b"; do
	if sh "$T/scripts/deploy.sh" hop linux-amd64 "$bad" >"$T/out" 2>"$T/err"; then
		echo "FAIL the path was accepted: $bad"; fails=$((fails + 1))
	elif grep -q 'skipped .*the path may contain only' "$T/err"; then
		echo "ok   the path is rejected: $bad"
	else
		echo "FAIL no rejection message for: $bad"; sed 's/^/     /' "$T/err"; fails=$((fails + 1))
	fi
done
check "no command in a rejected path ran" absent "$T/injected"

# 7. A group-writable directory is accepted only when its group is the user's private group. ls and id are
# replaced so that the check sees the ownership and groups of a RHEL-family user with umask 002.
mkdir -p "$T/fake"
cat >"$T/fake/ls" <<'EOF'
#!/bin/sh
if [ "$1" = -ldn ]; then echo "$FAKE_MODE 2 1000 $FAKE_DIR_GID 4096 Dec 6 03:32 $2"; else exec /bin/ls "$@"; fi
EOF
cat >"$T/fake/id" <<'EOF'
#!/bin/sh
case $1 in
-u) echo 1000 ;;
-g) echo 1000 ;;
-un) echo u1 ;;
-gn) echo "$FAKE_GROUP" ;;
*) exec /usr/bin/id "$@" ;;
esac
EOF
chmod +x "$T/fake/ls" "$T/fake/id"
group_case() { # group_case DESCRIPTION WANT(ok|unsafe) MODE DIR_GID GROUP_NAME
	rm -rf "$T/target"
	mkdir -p "$T/target"
	if (
		# shellcheck disable=SC2030 # the PATH of the subshell is meant
		PATH=$T/fake:$PATH FAKE_MODE=$3 FAKE_DIR_GID=$4 FAKE_GROUP=$5
		export PATH FAKE_MODE FAKE_DIR_GID FAKE_GROUP
		run
	); then got=ok; else got=unsafe; fi
	if [ "$got" = "$2" ]; then echo "ok   $1"; else
		echo "FAIL $1 (got $got)"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); fi
}
group_case "a 775 directory of the user's private group is accepted" ok drwxrwxr-x 1000 u1
group_case "a 775 directory of another group is rejected" unsafe drwxrwxr-x 2000 u1
group_case "a 775 directory of a shared primary group is rejected" unsafe drwxrwxr-x 1000 users
group_case "a directory writable by others is rejected" unsafe drwxr-xrwx 1000 u1
group_case "a 755 directory is accepted" ok drwxr-xr-x 1000 u1

# Sections 7b and 7c make directories with mkdir -m 700, which some shells on Windows cannot apply.
if mkdir -m 700 "$T/mode-probe-b" 2>/dev/null; then

# 7b. --persistent uses only the second default location, .local/bin/backscratcher (relative to the login
# directory, here $T/home), and is ignored with REMOTE_PATH.
mkdir -p "$T/home"
rm -rf "$T/target"
mkdir -p "$T/target"
chmod 700 "$T/target"
phome() { # phome ARGS...: runs deploy.sh with the login directory $T/home
	( DEPLOY_TEST_HOME=$T/home; export DEPLOY_TEST_HOME; sh "$T/scripts/deploy.sh" "$@" >"$T/out" 2>"$T/err" )
}
if phome --persistent hop linux-amd64 && grep -q "^deployed: .local/bin/backscratcher (version v2" "$T/out"; then
	echo "ok   --persistent installs at .local/bin/backscratcher"
else
	echo "FAIL --persistent"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1))
fi
check "--persistent placed the binary under the login directory" same "$T/bin/backscratcher-linux-amd64" "$T/home/.local/bin/backscratcher"
if phome hop --persistent linux-amd64 "$dest" && grep -q "^deployed: $dest " "$T/out"; then
	echo "ok   --persistent is ignored with REMOTE_PATH (and may follow ROUTE)"
else
	echo "FAIL --persistent with REMOTE_PATH"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1))
fi
rc=0
phome --persistent hop || rc=$?
if [ "$rc" -eq 2 ]; then echo "ok   a missing TYPE is a usage error"; else echo "FAIL a missing TYPE: exit code $rc"; fails=$((fails + 1)); fi
# Without --persistent the first default location, /tmp/backscratcher-<uid>/backscratcher, comes first. Only
# run when that directory does not exist yet, and remove it afterwards.
tmpdir=/tmp/backscratcher-$(id -u)
if [ ! -e "$tmpdir" ]; then
	rm -rf "${T:?}/home"
	mkdir -p "$T/home"
	if phome hop linux-amd64 && grep -q "^deployed: $tmpdir/backscratcher " "$T/out"; then
		echo "ok   the first default location is /tmp/backscratcher-<uid>"
	else
		echo "FAIL the first default location"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1))
	fi
	check "the second default location was not used" absent "$T/home/.local"
	rm -rf "$tmpdir"
else
	echo "skip the first default location: $tmpdir exists"
fi

# 7c. The remote commands of a Linux deployment: prepare, transfer and verify (three), and two when nothing is sent.
# The DNS adapter of the platform is the C library of the host plus a few bytes, which the loader preloads
# without a message, or a text file, which it cannot preload.
case $(uname -m) in
aarch64 | arm64) ht=linux-arm64 hloader=/lib/ld-linux-aarch64.so.1 ;;
*) ht=linux-amd64 hloader=/lib64/ld-linux-x86-64.so.2 ;;
esac
calls=$T/calls
count() { wc -l <"$calls" | tr -d ' '; }
crun() { # crun ARGS...: deploy.sh with the calls counted
	: >"$calls"
	( DEPLOY_TEST_CALLS=$calls; export DEPLOY_TEST_CALLS; sh "$T/scripts/deploy.sh" "$@" >"$T/out" 2>"$T/err" )
}
expect_calls() { # expect_calls DESCRIPTION N
	if [ "$(count)" = "$2" ]; then echo "ok   $1 ($2 remote commands)"; else
		echo "FAIL $1: $(count) remote commands, want $2"; fails=$((fails + 1)); fi
}
rm -rf "$T/target"
mkdir -p "$T/target"
chmod 700 "$T/target"
make_binary "$T/bin/backscratcher-$ht" v1
dest3=$T/target/inst/backscratcher
crun hop "$ht" "$dest3" || { echo "FAIL first deployment"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); }
expect_calls "a first deployment without an adapter" 3
crun hop "$ht" "$dest3" || fails=$((fails + 1))
expect_calls "an up-to-date deployment without an adapter" 2
if grep -q '^dns adapter unavailable: no libbackscratcher_dns-' "$T/out" && grep -q '^up to date: ' "$T/out"; then echo "ok   the output lines are unchanged"; else
	echo "FAIL output lines"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); fi

hlibc=
if [ -e "$hloader" ] && command -v ldd >/dev/null 2>&1; then
	hlibc=$(ldd /bin/ls 2>/dev/null | awk '/libc\.so/ { print $3; exit }')
fi
if [ -n "$hlibc" ] && [ -f "$hlibc" ]; then
	make_adapter() { cp "$hlibc" "$T/bin/libbackscratcher_dns-$ht.so"; printf '%s' "$1" >>"$T/bin/libbackscratcher_dns-$ht.so"; }
	make_adapter v1
	rm -rf "$T/target"
	mkdir -p "$T/target"
	chmod 700 "$T/target"
	crun hop "$ht" "$dest3" || { echo "FAIL deployment with an adapter"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); }
	expect_calls "a first deployment with the binary and the adapter in one transfer" 3
	check "the adapter is placed beside the binary" same "$T/bin/libbackscratcher_dns-$ht.so" "$T/target/inst/libbackscratcher_dns.so"
	if grep -q "^dns adapter deployed: $T/target/inst/libbackscratcher_dns.so\$" "$T/out"; then echo "ok   the adapter line shows its absolute path"; else
		echo "FAIL adapter line"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); fi
	check "no .new file is left beside the adapter" absent "$T/target/inst/libbackscratcher_dns.so.new"
	crun hop "$ht" "$dest3" || fails=$((fails + 1))
	expect_calls "an up-to-date deployment with an adapter" 2
	grep -q '^dns adapter up to date: ' "$T/out" || { echo "FAIL up-to-date adapter line"; fails=$((fails + 1)); }

	# A new binary and a new adapter without head -c on the target: one transfer command per file.
	make_binary "$T/bin/backscratcher-$ht" v2
	make_adapter v2
	mkdir -p "$T/nohead"
	cat >"$T/nohead/head" <<'EOF'
#!/bin/sh
if [ "${1:-}" = -c ]; then echo "head: invalid option -- c" >&2; exit 1; fi
for h in /usr/bin/head /bin/head; do [ -x "$h" ] && exec "$h" "$@"; done
exit 1
EOF
	chmod +x "$T/nohead/head"
	# shellcheck disable=SC2031 # the PATH of the subshell is meant
	( PATH=$T/nohead:$PATH; export PATH; crun hop "$ht" "$dest3" ) || { echo "FAIL deployment without head -c"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); }
	expect_calls "a deployment of two files without head -c" 4
	check "the new binary is placed" same "$T/bin/backscratcher-$ht" "$dest3"
	check "the new adapter is placed" same "$T/bin/libbackscratcher_dns-$ht.so" "$T/target/inst/libbackscratcher_dns.so"

	# The adapter that the loader cannot preload is removed again, and the deployment still succeeds.
	make_binary "$T/bin/backscratcher-$ht" v3
	printf 'adapter v3\n' >"$T/bin/libbackscratcher_dns-$ht.so"
	crun hop "$ht" "$dest3" || { echo "FAIL deployment with an adapter that cannot be preloaded"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); }
	expect_calls "a deployment whose adapter cannot be preloaded" 3
	grep -q '^dns adapter unavailable: the target cannot preload it' "$T/out" || { echo "FAIL preload message"; sed 's/^/     /' "$T/out" "$T/err"; fails=$((fails + 1)); }
	check "the adapter that cannot be preloaded is removed" absent "$T/target/inst/libbackscratcher_dns.so"

	# A binary that does not run is removed again together with the adapter placed by the same run.
	printf '#!/bin/sh\nexit 1\n' >"$T/bin/backscratcher-$ht"
	chmod 755 "$T/bin/backscratcher-$ht"
	make_adapter v4
	if crun hop "$ht" "$dest3"; then echo "FAIL a binary that does not run was reported as a success"; fails=$((fails + 1)); else echo "ok   a binary that does not run is a failure"; fi
	grep -q "^removed $dest3 again\$" "$T/err" || { echo "FAIL no removal message"; sed 's/^/     /' "$T/err"; fails=$((fails + 1)); }
	check "the binary that does not run is removed" absent "$dest3"
	check "the adapter of the same run is removed" absent "$T/target/inst/libbackscratcher_dns.so"
	check "the directory made by an earlier run stays" test -d "$T/target/inst"
	rm -f "$T/bin/libbackscratcher_dns-$ht.so"
else
	echo "skip the DNS adapter transfer: needs glibc ($hloader) and ldd on the host"
fi
make_binary "$T/bin/backscratcher-$ht" v1

else
	echo "skip --persistent and the remote commands of a Linux deployment: mkdir -m 700 is not supported by this shell"
fi

# 8. ps_encode (Windows commands) gives one line without quotes, % or $ that decodes to the script.
# shellcheck disable=SC2016 # PowerShell text
script='$p = '"'"'C:/x/backscratcher.exe'"'"'; if (Test-Path $p) { "100%" }'
# shellcheck source=../scripts/ps.sh
cmd=$(. "$SKILL/scripts/ps.sh" && ps_encode "$script")
case $cmd in
powershell\ -NoProfile\ -NonInteractive\ -EncodedCommand\ *) ;;
*) echo "FAIL ps_encode prefix: $cmd"; fails=$((fails + 1)) ;;
esac
case ${cmd##* } in
*[!A-Za-z0-9+/=]* | '') echo "FAIL ps_encode gives characters other than Base64: ${cmd##* }"; fails=$((fails + 1)) ;;
esac
decoded=$(printf '%s' "${cmd##* }" | base64 -d | iconv -f UTF-16LE -t UTF-8)
if [ "$(printf '%s\n' "$decoded" | tail -n 1)" = "$script" ]; then echo "ok   ps_encode decodes to the script"; else
	echo "FAIL ps_encode decodes to: $decoded"; fails=$((fails + 1)); fi
[ "$fails" -eq 0 ]
