#!/bin/sh
# Offline test for backscratcher-connect/scripts/probe.sh: options that need quoting are passed as
# --args-b64 STRING made by the local backscratcher, plain options as they are.
# remote.sh is replaced by a stub that records the command line and answers like backscratcher.
# The local backscratcher is $BACKSCRATCHER_BRIDGE; without it the test builds one with go into its
# temporary directory.
# Usage: sh tests/probe.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
bridge=${BACKSCRATCHER_BRIDGE:-}
if [ -z "$bridge" ]; then
	if ! command -v go >/dev/null 2>&1; then
		echo "FAIL set BACKSCRATCHER_BRIDGE to a backscratcher executable, or put go on PATH" >&2
		exit 1
	fi
	bridge=$T/backscratcher
	(cd "$SKILL/../../.." && CGO_ENABLED=0 go build -o "$bridge" ./cmd/backscratcher)
fi
unset BACKSCRATCHER_BRIDGE BACKSCRATCHER_PROBE_QUOTE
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
pre="/p/backscratcher --mcp --finish-on-eof"

# shape prints the recorded command with every --args-b64 value replaced by B64, and writes the decoded
# values (one JSON string per line, a "--" line after each --args-b64) to $T/decoded.
shape() {
	: >"$T/decoded"
	_next='' _shape=''
	# The command holds no quotes after probe.sh: every word is plain or a Base64 value.
	# shellcheck disable=SC2013
	for _w in $(cat "$T/cmd"); do
		if [ -n "$_next" ]; then
			"$bridge" args decode "$_w" | tr -d '\r' >>"$T/decoded" || echo "(decode failed: $_w)" >>"$T/decoded"
			echo -- >>"$T/decoded"
			_w=B64 _next=
		fi
		[ "$_w" != --args-b64 ] || _next=1
		_shape="$_shape${_shape:+ }$_w"
	done
	printf '%s' "$_shape"
}

# expect DESCRIPTION EXPECTED_SHAPE EXPECTED_DECODED -- ARGS...
# EXPECTED_DECODED lists the JSON strings of each --args-b64 in order, each group ended by a "--" line.
expect() {
	d=$1 want=$2 want_decoded=$3
	shift 4
	rm -f "$T/cmd"
	if BACKSCRATCHER_BRIDGE=$bridge sh "$T/scripts/probe.sh" hop /p/backscratcher "$@" >"$T/out" 2>&1 &&
		got=$(shape) && [ "$got" = "$want" ] && [ "$(cat "$T/decoded")" = "$want_decoded" ]; then
		echo "ok   $d"
	else
		echo "FAIL $d"
		echo "     want: $want"
		echo "     got:  ${got:-$(cat "$T/cmd" 2>/dev/null)}"
		echo "     want decoded:"
		printf '%s\n' "$want_decoded" | sed 's/^/       /'
		echo "     got decoded:"
		sed 's/^/       /' "$T/decoded" 2>/dev/null || true
		sed 's/^/     /' "$T/out"
		fails=$((fails + 1))
	fi
}

expect "plain options stay as they are" \
	"$pre --timeout 30s --allow-path /a/b,c:d@e%f+g=h" "" -- --timeout 30s --allow-path /a/b,c:d@e%f+g=h
expect "an option with spaces and quotes becomes --args-b64 in its place" \
	"$pre --tools all --init-command --args-b64 B64" '"call a b"
--' -- --tools all --init-command "call a b"
# shellcheck disable=SC2016 # the literal $HOME is the value under test
expect "consecutive options that need quoting share one --args-b64" \
	"$pre --init-shell bash --args-b64 B64 --timeout 3s" '"--init-command=echo \"a b\"; . ./it'\''s.sh"
"$HOME \\x"
--' -- --init-shell bash "--init-command=echo \"a b\"; . ./it's.sh" '$HOME \x' --timeout 3s
expect "separated runs get one --args-b64 each" \
	"$pre --init-command --args-b64 B64 --allow-path --args-b64 B64" '"call \"C:\\x y\\a.cmd\""
--
"/a b"
"it'\''s"
--' -- --init-command 'call "C:\x y\a.cmd"' --allow-path "/a b" "it's"
expect "empty option" \
	"$pre --init-command --args-b64 B64" '""
--' -- --init-command ""
# args decode prints the UTF-8 of e with acute accent as it is and the newline as \n.
expect "non-ASCII and a newline" \
	"$pre --init-command --args-b64 B64" "$(printf '"echo \303\251\\nx"\n--')" -- --init-command "$(printf 'echo \303\251\nx')"
nl='
'
# shellcheck disable=SC1003 # the value ends with a backslash
expect "a trailing newline and options past the ninth" \
	"$pre --a 1 --b 2 --c 3 --d 4 --e --args-b64 B64 --f --args-b64 B64" '"x y\n"
--
"z\\"
--' -- --a 1 --b 2 --c 3 --d 4 --e "x y$nl" --f 'z\'

# Any non-empty BACKSCRATCHER_PROBE_QUOTE is rejected with exit status 2; an empty one is ignored.
for v in posix cmd powershell; do
	rc=0
	BACKSCRATCHER_PROBE_QUOTE=$v BACKSCRATCHER_BRIDGE=$bridge sh "$T/scripts/probe.sh" hop /p/backscratcher --a b >"$T/out" 2>&1 || rc=$?
	if [ "$rc" -eq 2 ] && grep -q 'BACKSCRATCHER_PROBE_QUOTE is no longer needed.*--args-b64' "$T/out"; then
		echo "ok   BACKSCRATCHER_PROBE_QUOTE=$v is rejected with exit status 2"
	else
		echo "FAIL BACKSCRATCHER_PROBE_QUOTE=$v: exit status $rc"
		sed 's/^/     /' "$T/out"
		fails=$((fails + 1))
	fi
done
if BACKSCRATCHER_PROBE_QUOTE='' BACKSCRATCHER_BRIDGE=$bridge sh "$T/scripts/probe.sh" hop /p/backscratcher --a b >"$T/out" 2>&1; then
	echo "ok   an empty BACKSCRATCHER_PROBE_QUOTE is ignored"
else
	echo "FAIL an empty BACKSCRATCHER_PROBE_QUOTE"
	sed 's/^/     /' "$T/out"
	fails=$((fails + 1))
fi

# Without a local backscratcher: plain options still work, an option that needs quoting stops with NG.
if BACKSCRATCHER_BRIDGE='' PATH=/usr/bin:/bin sh "$T/scripts/probe.sh" hop /p/backscratcher --timeout 30s >"$T/out" 2>&1 &&
	[ "$(cat "$T/cmd")" = "$pre --timeout 30s" ]; then
	echo "ok   plain options need no local backscratcher"
else
	echo "FAIL plain options without a local backscratcher"
	sed 's/^/     /' "$T/out"
	fails=$((fails + 1))
fi
rm -f "$T/cmd"
rc=0
BACKSCRATCHER_BRIDGE='' PATH=/usr/bin:/bin sh "$T/scripts/probe.sh" hop /p/backscratcher --allow-path "/a b" >"$T/out" 2>&1 || rc=$?
if [ "$rc" -eq 1 ] && grep -q '^NG: .*no local backscratcher' "$T/out" && [ ! -e "$T/cmd" ]; then
	echo "ok   an option that needs quoting without a local backscratcher stops with NG and exit status 1"
else
	echo "FAIL missing local backscratcher: exit status $rc"
	sed 's/^/     /' "$T/out"
	fails=$((fails + 1))
fi
rc=0
BACKSCRATCHER_BRIDGE=$T/none sh "$T/scripts/probe.sh" hop /p/backscratcher --allow-path "/a b" >"$T/out" 2>&1 || rc=$?
if [ "$rc" -eq 1 ] && grep -q '^NG: ' "$T/out" && [ ! -e "$T/cmd" ]; then
	echo "ok   a BACKSCRATCHER_BRIDGE that does not run stops with NG and exit status 1"
else
	echo "FAIL BACKSCRATCHER_BRIDGE that does not run: exit status $rc"
	sed 's/^/     /' "$T/out"
	fails=$((fails + 1))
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
BACKSCRATCHER_PROBE_INFO=1 BACKSCRATCHER_BRIDGE=$bridge sh "$T/scripts/probe.sh" hop /p/backscratcher --allow-path "/a b" >"$T/out" 2>&1
if [ "$(wc -l <"$T/in")" -eq 4 ] && [ "$(sed -n 4p "$T/in")" = '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"sys_get_info","arguments":{}}}' ] &&
	[ "$(sed -n 3p "$T/out")" = 'sys_get_info:' ] && grep -q '^{"jsonrpc":"2.0","id":3,.*info-body' "$T/out" &&
	[ "$(sed -n 1p "$T/out")" = 'OK: "serverInfo":{"name":"backscratcher","version":"t"}' ] &&
	[ "$(shape)" = "$pre --allow-path --args-b64 B64" ] && [ "$(cat "$T/decoded")" = '"/a b"
--' ]; then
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
