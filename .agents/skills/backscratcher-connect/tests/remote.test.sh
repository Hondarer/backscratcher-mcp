#!/bin/sh
# Offline test for backscratcher-connect/scripts/remote.sh: route elements must not run commands or
# become ssh options. ssh is replaced by a stub that records its arguments, one per line.
# Usage: sh tests/remote.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/bin"
# Run in the temporary directory, so that a command that the old quoting would run stays there.
cd "$T"
cat >"$T/bin/ssh" <<'EOF'
#!/bin/sh
for a; do printf '%s\n' "$a"; done >"$REMOTE_TEST_ARGS"
EOF
chmod +x "$T/bin/ssh"
PATH=$T/bin:$PATH
REMOTE_TEST_ARGS=$T/args
export PATH REMOTE_TEST_ARGS
fails=0
pass() { echo "ok   $1"; }
fail() {
	echo "FAIL $1"
	[ ! -f "$T/args" ] || sed 's/^/     arg: /' "$T/args"
	[ ! -f "$T/err" ] || sed 's/^/     err: /' "$T/err"
	fails=$((fails + 1))
}
run() { rm -f "$T/args"; sh "$SKILL/scripts/remote.sh" "$@" >"$T/out" 2>"$T/err"; }

# The command the first hop runs is the last argument of the local ssh: the next ssh with the later hop name
# quoted, so that the shell of the first hop does not run the part after ;.
# (Route elements are split at commas and spaces, so the name has no space.)
want="ssh -T -o BatchMode=yes 't;touch\$(echo)x' 'echo hi'"
# shellcheck disable=SC2016 # the $(...) is part of the hop name, not for this shell
if run 'hop1,t;touch$(echo)x' 'echo hi' && [ "$(tail -n 1 "$T/args")" = "$want" ]; then
	pass "a later hop name reaches ssh as one quoted argument"
else
	fail "a later hop name is not quoted"
fi
for route in '-oProxyCommand=touch x' 'hop1,-oProxyCommand=x' 'podman:-x' 'hop1,docker:--privileged'; do
	if run "$route" true; then
		fail "a route element starting with - was accepted: $route"
	elif [ "$?" -eq 2 ] && grep -q 'must not start with -' "$T/err" && [ ! -f "$T/args" ]; then
		pass "a route element starting with - is rejected: $route"
	else
		fail "unexpected result for: $route"
	fi
done

# Glob characters in a hop name are not expanded to local file names.
touch "$T/hop-file"
if run 'hop*' true && [ "$(sed -n '$p' "$T/args" | head -n 1)" = true ] && grep -qx 'hop\*' "$T/args"; then
	pass "a hop name with glob characters is not expanded"
else
	fail "a hop name with glob characters was changed"
fi
[ "$fails" -eq 0 ]
