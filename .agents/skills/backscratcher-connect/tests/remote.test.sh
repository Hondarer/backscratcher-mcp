#!/bin/sh
# Offline test for backscratcher-connect/scripts/remote.sh: route elements must not run commands or
# become ssh options. ssh is replaced by a stub that records its arguments, one per line.
# Usage: sh tests/remote.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/bin"
# Run in the temporary directory, so that files made by a command that wrong quoting would run stay there.
cd "$T"
cat >"$T/bin/ssh" <<'EOF'
#!/bin/sh
for a; do printf '%s\n' "$a"; done >"$REMOTE_TEST_ARGS"
EOF
for rt in podman docker kubectl myssh; do cp "$T/bin/ssh" "$T/bin/$rt"; done
chmod +x "$T/bin/ssh" "$T/bin/podman" "$T/bin/docker" "$T/bin/kubectl" "$T/bin/myssh"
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
want="ssh -T -o BatchMode=yes 't;touch\$(echo)x' echo hi"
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

# args_are WANT... : the recorded arguments, one per line, equal the given ones.
args_are() {
	printf '%s\n' "$@" >"$T/want"
	cmp -s "$T/want" "$T/args"
}
arg() { sed -n "$1p" "$T/args"; }

# A single hop: ssh -T OPTS HOST COMMAND with the command as one argument.
if run target 'echo "a b"; id' && args_are -T -o BatchMode=yes target 'echo "a b"; id'; then
	pass "a single hop passes the command as one argument"
else
	fail "a single hop"
fi
# A hop name and a command made only of letters, digits, _@%+=:,./- and spaces reach the shell of the
# jump host unquoted, so that cmd and PowerShell read them as POSIX shells do.
if run 'h1,user@t2' 'C:/Users/u/backscratcher.exe --mcp --finish-on-eof --args-b64 QUJD+/=' &&
	[ "$(arg 5)" = "ssh -T -o BatchMode=yes user@t2 C:/Users/u/backscratcher.exe --mcp --finish-on-eof --args-b64 QUJD+/=" ]; then
	pass "plain words are not quoted for the jump host"
else
	fail "plain words are quoted"
fi
# Three hops with plain words: no quoting at any hop.
if run 'h1,t2,t3' 'echo hi' && [ "$(arg 4)" = h1 ] && [ "$(arg 5)" = "ssh -T -o BatchMode=yes t2 ssh -T -o BatchMode=yes t3 echo hi" ]; then
	pass "nested hops with plain words are not quoted"
else
	fail "nested hops with plain words"
fi
# Other characters keep the single quotes, once per jump host: the shell of each jump host evaluates the
# next ssh command.
# shellcheck disable=SC2016 # the dollar sign is for the target
if run 'h1,t2,t3' 'echo "$HOME"' && [ "$(arg 5)" = "ssh -T -o BatchMode=yes t2 'ssh -T -o BatchMode=yes t3 '\''echo \"\$HOME\"'\'''" ]; then
	pass "nested hops are quoted once per jump host when the command has other characters"
else
	fail "nested hops with other characters"
fi
if run 'h1,t2' "echo 'it'" && [ "$(arg 5)" = "ssh -T -o BatchMode=yes t2 'echo '\''it'\'''" ]; then
	pass "a single quote in the command is escaped"
else
	fail "a single quote in the command"
fi
for c in 'a\b' 'a;b' 'a&b' 'a|b' 'a>b' 'a~b' 'a	b' ' '; do
	if run 'h1,t2' "$c" && [ "$(arg 5)" = "ssh -T -o BatchMode=yes t2 '$c'" ]; then
		pass "a command with other characters is single-quoted: $c"
	else
		fail "a command with other characters is not single-quoted: $c"
	fi
done
# BACKSCRATCHER_SSH_OPTS applies to every hop.
if (export BACKSCRATCHER_SSH_OPTS='-o ConnectTimeout=5'; run 'h1,t2' true) && [ "$(arg 3)" = ConnectTimeout=5 ] && [ "$(arg 5)" = "ssh -T -o ConnectTimeout=5 t2 true" ]; then
	pass "BACKSCRATCHER_SSH_OPTS applies to every hop"
else
	fail "BACKSCRATCHER_SSH_OPTS"
fi
# The options reach the shell of each jump host as they are; with other characters in them, the outer
# command is single-quoted for the first jump host.
rm -f "$T/args"
if BACKSCRATCHER_SSH_OPTS='-F C:\t\cfg' sh "$SKILL/scripts/remote.sh" 'h1,t2,t3' true >"$T/out" 2>"$T/err" && [ "$(arg 5)" = "ssh -T -F C:\t\cfg t2 'ssh -T -F C:\t\cfg t3 true'" ]; then
	pass "BACKSCRATCHER_SSH_OPTS with other characters is passed as it is"
else
	fail "BACKSCRATCHER_SSH_OPTS with other characters"
fi
# BACKSCRATCHER_SSH replaces the first ssh and puts BatchMode=no before the options (the first value wins).
if (export BACKSCRATCHER_SSH="$T/bin/myssh"; run target true) && args_are -T -o BatchMode=no -o BatchMode=yes target true; then
	pass "BACKSCRATCHER_SSH replaces the first ssh and puts BatchMode=no first"
else
	fail "BACKSCRATCHER_SSH"
fi

# A container as the last element: its runtime runs exec -i (never -t) with the name and the sh -c command quoted.
if run podman:web "echo 'x y'" && args_are exec -i web sh -c "echo 'x y'"; then
	pass "podman:NAME runs podman exec -i locally"
else
	fail "podman:NAME"
fi
if (export BACKSCRATCHER_PODMAN_OPTS='--user dev'; run podman:web true) && args_are exec -i --user dev web sh -c true; then
	pass "BACKSCRATCHER_PODMAN_OPTS is passed to podman exec"
else
	fail "BACKSCRATCHER_PODMAN_OPTS"
fi
if (export BACKSCRATCHER_DOCKER_OPTS='--user dev'; run docker:web true) && args_are exec -i --user dev web sh -c true; then
	pass "docker:NAME runs docker exec -i locally"
else
	fail "docker:NAME"
fi
if (export BACKSCRATCHER_KUBECTL_OPTS='-n app'; run kubectl:pod1 true) && args_are exec -i -n app pod1 -- sh -c true; then
	pass "kubectl:POD runs kubectl exec -i locally"
else
	fail "kubectl:POD"
fi
# With a jump host, the runtime command is the command that the jump host runs.
if run 'hop1,podman:web' "echo 'x'" && args_are -T -o BatchMode=yes hop1 "podman exec -i  'web' sh -c 'echo '\''x'\'''"; then
	pass "hop,podman:NAME runs podman exec on the jump host"
else
	fail "hop,podman:NAME"
fi
# The container name is quoted for the shell that runs it.
if run 'hop1,docker:a;b' true && [ "$(arg 5)" = "docker exec -i  'a;b' sh -c 'true'" ]; then
	pass "a container name is quoted"
else
	fail "a container name is not quoted"
fi
# Malformed routes exit 2 without running anything.
for route in 'podman:' ',' 'podman:web,hop1' 'hop1,docker:web,hop2'; do
	if run "$route" true; then
		fail "a malformed route was accepted: $route"
	elif [ "$?" -eq 2 ] && [ ! -f "$T/args" ]; then
		pass "a malformed route is rejected: $route"
	else
		fail "unexpected result for: $route"
	fi
done
if sh "$SKILL/scripts/remote.sh" onlyroute >"$T/out" 2>"$T/err"; [ "$?" -eq 2 ] && grep -q '^usage:' "$T/err"; then
	pass "a missing command prints the usage and exits 2"
else
	fail "a missing command"
fi
[ "$fails" -eq 0 ]
