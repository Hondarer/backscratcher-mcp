#!/bin/sh
# Offline test for backscratcher-connect/scripts/probe.sh: option quoting for the target shell.
# remote.sh is replaced by a stub that records the command line and answers like backscratcher.
# Usage: sh tests/probe.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/scripts/lib"
cp "$SKILL/scripts/probe.sh" "$T/scripts/probe.sh"
cp "$SKILL/scripts/lib/posix.sh" "$T/scripts/lib/"
cat >"$T/scripts/remote.sh" <<'EOF'
#!/bin/sh
printf '%s' "$2" >"$PROBE_TEST_CMD"
cat >"$PROBE_TEST_IN"
printf '%s\n' '{"jsonrpc":"2.0","id":1,"result":{"serverInfo":{"name":"backscratcher","version":"t"}}}' \
	'{"jsonrpc":"2.0","id":2,"result":{"tools":[{"name":"sys_get_info"}]}}'
if grep -q '"id":3' "$PROBE_TEST_IN"; then
	printf '%s\n' '{"jsonrpc":"2.0","id":3,"result":{"content":[{"type":"text","text":"info-body"}]}}'
fi
EOF
chmod +x "$T/scripts/probe.sh" "$T/scripts/remote.sh"
export PROBE_TEST_CMD="$T/cmd"
export PROBE_TEST_IN="$T/in"
# probe.sh keeps standard error in a temporary file; an own TMPDIR shows whether one is left behind.
mkdir "$T/tmp"
TMPDIR=$T/tmp
export TMPDIR
fails=0
expect() { # expect DESCRIPTION EXPECTED_COMMAND [ENV_ASSIGNMENT] -- ARGS...
	d=$1 want=$2 envs=$3
	shift 4
	if env "$envs" sh "$T/scripts/probe.sh" hop /p/backscratcher "$@" >"$T/out" 2>&1 && [ "$(cat "$T/cmd")" = "$want" ]; then
		echo "ok   $d"
	else
		echo "FAIL $d"
		echo "     want: $want"
		echo "     got:  $(cat "$T/cmd" 2>/dev/null)"
		sed 's/^/     /' "$T/out"
		fails=$((fails + 1))
	fi
}
expect "plain options stay as they are" \
	"/p/backscratcher --mcp --finish-on-eof --timeout 30s" X=1 -- --timeout 30s
expect "posix quoting of spaces and quotes" \
	"/p/backscratcher --mcp --finish-on-eof --init-shell bash --init-command 'echo \"a b\"; . ./it'\\''s.sh'" X=1 -- --init-shell bash --init-command "echo \"a b\"; . ./it's.sh"
expect "empty argument" \
	"/p/backscratcher --mcp --finish-on-eof --init-command ''" X=1 -- --init-command ""
expect "powershell quoting" \
	"/p/backscratcher --mcp --finish-on-eof --init-command 'call a b; it''s'" BACKSCRATCHER_PROBE_QUOTE=powershell -- --init-command "call a b; it's"
expect "cmd quoting" \
	"/p/backscratcher --mcp --finish-on-eof --init-command \"call \\\"C:\\x y\\a.cmd\\\"\"" BACKSCRATCHER_PROBE_QUOTE=cmd -- --init-command 'call "C:\x y\a.cmd"'
if BACKSCRATCHER_PROBE_QUOTE=nope sh "$T/scripts/probe.sh" hop /p/backscratcher --a "b c" >"$T/out" 2>&1; then
	echo "FAIL unknown quote style is accepted"
	fails=$((fails + 1))
else
	echo "ok   unknown quote style is rejected"
fi
# BACKSCRATCHER_PROBE_INFO: unset keeps the three requests and the two output lines.
sh "$T/scripts/probe.sh" hop /p/backscratcher >"$T/out" 2>&1
if [ "$(wc -l <"$T/in")" -eq 3 ] && ! grep -q sys_get_info "$T/in" && [ "$(wc -l <"$T/out")" -eq 2 ] &&
	[ "$(sed -n 1p "$T/out")" = 'OK: "serverInfo":{"name":"backscratcher","version":"t"}' ] &&
	[ "$(sed -n 2p "$T/out")" = 'tools: sys_get_info ' ]; then
	echo "ok   without BACKSCRATCHER_PROBE_INFO no sys_get_info is sent and the output is unchanged"
else
	echo "FAIL without BACKSCRATCHER_PROBE_INFO"
	cat "$T/in" "$T/out"
	fails=$((fails + 1))
fi
# Any value other than 1 behaves as unset.
BACKSCRATCHER_PROBE_INFO=0 sh "$T/scripts/probe.sh" hop /p/backscratcher >"$T/out" 2>&1
if [ "$(wc -l <"$T/in")" -eq 3 ] && [ "$(wc -l <"$T/out")" -eq 2 ]; then
	echo "ok   BACKSCRATCHER_PROBE_INFO=0 is the same as unset"
else
	echo "FAIL BACKSCRATCHER_PROBE_INFO=0"
	fails=$((fails + 1))
fi
BACKSCRATCHER_PROBE_INFO=1 sh "$T/scripts/probe.sh" hop /p/backscratcher --allow-path "/a b" >"$T/out" 2>&1
if [ "$(wc -l <"$T/in")" -eq 4 ] && [ "$(sed -n 4p "$T/in")" = '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"sys_get_info","arguments":{}}}' ] &&
	[ "$(sed -n 3p "$T/out")" = 'sys_get_info:' ] && grep -q '^{"jsonrpc":"2.0","id":3,.*info-body' "$T/out" &&
	[ "$(sed -n 1p "$T/out")" = 'OK: "serverInfo":{"name":"backscratcher","version":"t"}' ] && [ "$(cat "$T/cmd")" = "/p/backscratcher --mcp --finish-on-eof --allow-path '/a b'" ]; then
	echo "ok   BACKSCRATCHER_PROBE_INFO=1 sends sys_get_info after tools/list and prints the response"
else
	echo "FAIL BACKSCRATCHER_PROBE_INFO=1"
	cat "$T/in" "$T/out"
	fails=$((fails + 1))
fi
if [ -z "$(ls -A "$T/tmp")" ]; then
	echo "ok   no temporary file is left"
else
	echo "FAIL temporary files left: $(ls -A "$T/tmp")"
	fails=$((fails + 1))
fi
[ "$fails" -eq 0 ]