#!/bin/sh
# End-to-end test over SSH: an Oracle Linux 10 container runs sshd on a free port of 127.0.0.1, the skill's
# detect.sh, deploy.sh, status.sh and probe.sh run over that route, and backscratcher session start
# (the bridge relay) calls sys_get_info, exec_run, fs_write, fs_read, transfer_push, env_init,
# forward_open (a local forward) and the HTTP proxy through the client (with proxy_status).
# With a remote DNS adapter, a second session with --remote-dns checks that getaddrinfo in the
# container returns the result resolved on this machine (dns_status records the lookups).
# The same binary is the client, so the host must be Linux amd64 or arm64 (the image runs the host
# architecture). The SSH key, the known_hosts file and the ssh configuration are created in a temporary
# directory and passed with ssh -F, so the user's ~/.ssh is neither read nor changed.
# Usage: ssh-e2e.test.sh BACKSCRATCHER_LINUX [DNS_ADAPTER]
#   DNS_ADAPTER  libbackscratcher_dns-linux-<arch>.so for the host architecture (make dns-lib).
#                Without it, the remote DNS check is skipped.
# Environment:
#   BACKSCRATCHER_TEST_RUNTIME  container command, docker (default) or podman
#   BACKSCRATCHER_TEST_IMAGE    base image (default docker.io/library/oraclelinux:10)
set -eu

usage() {
	echo "usage: ssh-e2e.test.sh BACKSCRATCHER_LINUX [DNS_ADAPTER]" >&2
	exit 2
}

[ $# -eq 1 ] || [ $# -eq 2 ] || usage
client=$1
adapter=${2:-}
if [ ! -f "$client" ] || [ ! -x "$client" ]; then
	echo "not an executable file: $client" >&2
	exit 1
fi
if [ -n "$adapter" ] && [ ! -f "$adapter" ]; then
	echo "no such file: $adapter" >&2
	exit 1
fi
arch=$(uname -m)
case $(uname -s)/$arch in
Linux/x86_64) goarch=amd64 ;;
Linux/aarch64) goarch=arm64 ;;
*)
	echo "the Linux amd64 or arm64 binary must run on the host; got $(uname -s)/$arch" >&2
	exit 1
	;;
esac
runtime=${BACKSCRATCHER_TEST_RUNTIME:-docker}
case $runtime in
docker | podman) ;;
*)
	echo "BACKSCRATCHER_TEST_RUNTIME must be docker or podman" >&2
	exit 2
	;;
esac
for c in "$runtime" ssh ssh-keygen python3 curl; do
	if ! command -v "$c" >/dev/null 2>&1; then
		echo "$c is not on PATH" >&2
		exit 1
	fi
done
# Absolute paths: the skill scripts and the session run from other directories.
client=$(cd "$(dirname "$client")" && pwd)/$(basename "$client")
[ -z "$adapter" ] || adapter=$(cd "$(dirname "$adapter")" && pwd)/$(basename "$adapter")
skill=$(cd "$(dirname "$0")/.." && pwd)

base=${BACKSCRATCHER_TEST_IMAGE:-docker.io/library/oraclelinux:10}
image=bs-ssh-e2e:ol10
name=bs-ssh-e2e-$$
host_alias=bs-ssh-e2e
sess=bssshe2e
dns_sess=
listener=
# No spaces in the path: BACKSCRATCHER_SSH_OPTS is split into words.
T=$(mktemp -d /tmp/bs-ssh-e2e.XXXXXX)
export BACKSCRATCHER_SESSION_DIR="$T/sessions"
mkdir -m 700 "$BACKSCRATCHER_SESSION_DIR"
out=$T/out
err=$T/err

cleanup() {
	for s in "$sess" "$dns_sess"; do
		[ -n "$s" ] || continue
		"$client" session stop --session "$s" >/dev/null 2>&1 || true
	done
	if [ -n "$listener" ]; then
		kill "$listener" 2>/dev/null || true
	fi
	"$runtime" rm -f "$name" >/dev/null 2>&1 || true
	rm -rf "$T"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

# fail MESSAGE prints the message, the output of the last command and the log of the current session.
current=
fail() {
	echo "FAIL: $*" >&2
	for f in "$err" "$out"; do
		if [ -s "$f" ]; then
			echo "--- $(basename "$f") ---" >&2
			cat "$f" >&2
		fi
	done
	if [ -n "$current" ]; then
		echo "--- session log ---" >&2
		"$client" session logs --session "$current" >&2 || true
	fi
	exit 1
}

# call TOOL ARGS... calls a tool in the current session into $out and fails on an error.
call() {
	t=$1
	shift
	if ! "$client" call "$t" --session "$current" --quiet "$@" >"$out" 2>"$err"; then
		fail "call $t"
	fi
}
# has TEXT fails unless $out contains TEXT; has_re does the same for an extended regular expression.
has() { grep -F -- "$1" "$out" >/dev/null || fail "$2: no $1 in the result"; }
has_re() { grep -E -- "$1" "$out" >/dev/null || fail "$2: no match for $1 in the result"; }

echo "host: $arch"
echo "client: $("$client" --version)"
ssh -V 2>&1 | sed 's/^/ssh client: /'

# The image: sshd with generated host keys and an account e2e. The test key is installed after start.
printf 'FROM %s\nRUN dnf -y install openssh-server && dnf clean all && ssh-keygen -A && useradd -m e2e\n' "$base" |
	"$runtime" build -q -t "$image" - >/dev/null
# --dns 127.0.0.1: nothing answers DNS in the container, so names resolve only through remote-dns.
"$runtime" run -d --name "$name" --dns 127.0.0.1 -p 127.0.0.1::22 "$image" /usr/sbin/sshd -D -e >/dev/null
port=$("$runtime" port "$name" 22/tcp | sed -n 's/^127\.0\.0\.1:\([0-9][0-9]*\)$/\1/p' | head -n 1)
[ -n "$port" ] || fail "no published port for 22/tcp"
# shellcheck disable=SC2016 # the container shell expands the variables
echo "image: $base ($("$runtime" exec "$name" sh -c '. /etc/os-release; echo "$PRETTY_NAME, $(uname -m)"'))"
echo "sshd: $("$runtime" exec "$name" rpm -q openssh-server), 127.0.0.1:$port"

ssh-keygen -q -t ed25519 -N '' -C bs-ssh-e2e -f "$T/id_ed25519"
"$runtime" exec -i "$name" sh -c 'install -d -m 700 -o e2e -g e2e /home/e2e/.ssh &&
	cat >/home/e2e/.ssh/authorized_keys && chown e2e:e2e /home/e2e/.ssh/authorized_keys &&
	chmod 600 /home/e2e/.ssh/authorized_keys' <"$T/id_ed25519.pub"
hostkey=$("$runtime" exec "$name" cat /etc/ssh/ssh_host_ed25519_key.pub | cut -d' ' -f1,2)
printf '%s %s\n' "$host_alias" "$hostkey" >"$T/known_hosts"
cat >"$T/ssh_config" <<EOF
Host $host_alias
	HostName 127.0.0.1
	Port $port
	User e2e
	IdentityFile "$T/id_ed25519"
	IdentitiesOnly yes
	IdentityAgent none
	HostKeyAlias $host_alias
	UserKnownHostsFile "$T/known_hosts"
	GlobalKnownHostsFile /dev/null
	StrictHostKeyChecking yes
	BatchMode yes
	ConnectTimeout 10
EOF
BACKSCRATCHER_SSH_OPTS="-F $T/ssh_config -o BatchMode=yes"
export BACKSCRATCHER_SSH_OPTS

i=0
until ssh -F "$T/ssh_config" -T "$host_alias" true >"$out" 2>"$err"; do
	i=$((i + 1))
	[ "$i" -lt 30 ] || fail "ssh to the container"
	sleep 1
done
echo "ok   ssh"

# A copy of the skill with bin/ holding the client binary (and the adapter), as make dist would leave it.
mkdir "$T/skill" "$T/skill/bin"
cp -R "$skill/scripts" "$T/skill/"
cp "$client" "$T/skill/bin/backscratcher-linux-$goarch"
[ -z "$adapter" ] || cp "$adapter" "$T/skill/bin/libbackscratcher_dns-linux-$goarch.so"
version=$("$client" --version | sed -n 's/^backscratcher //p' | head -n 1)
echo "$version" >"$T/skill/bin/VERSION"
scripts=$T/skill/scripts

if ! "$scripts/detect.sh" "$host_alias" >"$out" 2>"$err"; then
	fail "detect.sh"
fi
[ "$(cat "$out")" = "linux-$goarch" ] || fail "detect.sh: expected linux-$goarch"
echo "ok   detect.sh: linux-$goarch"

if ! "$scripts/deploy.sh" "$host_alias" "linux-$goarch" >"$out" 2>"$err"; then
	fail "deploy.sh"
fi
path=$(tail -n 1 "$out" | sed -n 's/^deployed: \([^ ]*\) (version .*/\1/p')
[ -n "$path" ] || fail "deploy.sh: no deployed: line"
library=$(sed -n 's/^dns adapter deployed: //p' "$out")
if [ -n "$adapter" ] && [ -z "$library" ]; then
	fail "deploy.sh: the DNS adapter was not deployed"
fi
echo "ok   deploy.sh: $path${library:+, adapter $library}"

if ! BACKSCRATCHER_BRIDGE=$client "$scripts/status.sh" "$host_alias" "$path" >"$out" 2>"$err"; then
	fail "status.sh"
fi
has 'status: consistent' status.sh
echo "ok   status.sh"

if ! "$scripts/probe.sh" "$host_alias" "$path" >"$out" 2>"$err"; then
	fail "probe.sh"
fi
has 'OK: ' probe.sh
has 'exec_run' probe.sh
echo "ok   probe.sh"

# An option value with a space, a double quote, a single quote, a dollar sign and a backslash must reach
# backscratcher unchanged through the login shell of the container (bash). probe.sh passes it with
# --args-b64, made by the local backscratcher (the same binary). sys_get_info lists the allowed paths.
# shellcheck disable=SC2016 # the dollar sign must stay literal
odd='/tmp/e2e probe "q" it'\''s $HOME \x'
if ! BACKSCRATCHER_PROBE_INFO=1 BACKSCRATCHER_BRIDGE=$client "$scripts/probe.sh" "$host_alias" "$path" --allow-path "$odd" >"$out" 2>"$err"; then
	fail "probe.sh with an option value that needs quoting"
fi
has 'OK: ' "probe.sh with sys_get_info"
if ! sed -n '/^sys_get_info:$/{n;p;}' "$out" | ODD=$odd python3 -c '
import json, os, sys
r = json.loads(sys.stdin.readline())
c = r["result"]
info = c.get("structuredContent") or json.loads(c["content"][0]["text"])
want = "Writable paths: " + os.environ["ODD"]
sys.exit(0 if want in info.get("restrictions", []) else 1)
' >"$T/odd.out" 2>&1; then
	fail "probe.sh: sys_get_info does not report --allow-path unchanged"
fi
echo "ok   probe.sh (--args-b64): --allow-path with space, double quote, single quote, dollar and backslash arrives unchanged"

# A local HTTP server that appends each request path to a log file. The same script serves inside
# the container for the local forward.
cat >"$T/listener.py" <<'EOF'
import http.server, os, sys

class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        with open(sys.argv[2], "a") as log:
            log.write(self.path + "\n")
        body = b"bs-ssh-e2e-ok\n"
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass

server = http.server.HTTPServer(("127.0.0.1", int(sys.argv[1])), Handler)
with open(sys.argv[3] + ".tmp", "w") as f:
    f.write(str(server.server_address[1]))
os.rename(sys.argv[3] + ".tmp", sys.argv[3])
server.serve_forever()
EOF
python3 "$T/listener.py" 0 "$T/host.log" "$T/host.port" &
listener=$!
i=0
until [ -s "$T/host.port" ]; do
	i=$((i + 1))
	[ "$i" -lt 50 ] || fail "the local HTTP server did not start"
	sleep 0.1
done
hport=$(cat "$T/host.port")
: >"$T/host.log"
cport=18080

# count FILE TEXT prints how many lines of FILE are TEXT.
count() { grep -c -x -F -- "$2" "$1" || true; }

current=$sess
if ! "$client" session start --detach --session "$sess" \
	--proxy --proxy-allow-host "127.0.0.1:$hport" --forward-local-allow-host "127.0.0.1:$cport" -- \
	ssh -F "$T/ssh_config" -T "$host_alias" "$path" --mcp --permit-proxy --permit-forward-local >"$out" 2>"$err"; then
	fail "session start"
fi
echo "ok   session start"

call sys_get_info
has '"os":"linux"' sys_get_info
has "\"arch\":\"$goarch\"" sys_get_info
has '"user":"e2e"' sys_get_info
echo "ok   sys_get_info: arch $goarch"

call exec_run command='printf %s bs-ssh-e2e-exec; id -un'
has '"exit_code":0' exec_run
has '"stdout":"bs-ssh-e2e-exece2e\n"' exec_run
echo "ok   exec_run"

call fs_write path=/tmp/bs-ssh-e2e-listener.py content=@"$T/listener.py"
call fs_read path=/tmp/bs-ssh-e2e-listener.py
has 'server.serve_forever()' fs_read
echo "ok   fs_write, fs_read"

head -c 1048576 /dev/urandom >"$T/blob"
sum=$(sha256sum "$T/blob" | cut -d' ' -f1)
call transfer_push local_path="$T/blob" remote_path=/tmp/bs-ssh-e2e-blob
has '"bytes":1048576' transfer_push
call exec_run command='sha256sum /tmp/bs-ssh-e2e-blob'
has "\"stdout\":\"$sum  /tmp/bs-ssh-e2e-blob\\n\"" "transfer_push SHA-256"
echo "ok   transfer_push: 1 MiB, sha256 $sum"

call env_init command='export BS_SSH_E2E_VAR=bs-ssh-e2e-env'
has '"applied":true' env_init
# The single-quoted text is a command for the target: $ must reach it unexpanded.
# shellcheck disable=SC2016
call exec_run command='printf %s "$BS_SSH_E2E_VAR"'
has '"stdout":"bs-ssh-e2e-env"' "env_init in exec_run"
echo "ok   env_init"

# Local forward: this machine listens and the target connects to the server in the container.
"$runtime" exec -d "$name" python3 /tmp/bs-ssh-e2e-listener.py "$cport" /tmp/bs-ssh-e2e-fwd.log /tmp/bs-ssh-e2e-fwd.port >/dev/null
i=0
until "$runtime" exec "$name" test -s /tmp/bs-ssh-e2e-fwd.port; do
	i=$((i + 1))
	[ "$i" -lt 50 ] || fail "the HTTP server in the container did not start"
	sleep 0.1
done
call forward_open direction=local host=127.0.0.1 port="$cport"
lport=$(sed -n 's/.*"listen_port":\([0-9][0-9]*\).*/\1/p' "$out")
[ -n "$lport" ] || fail "forward_open: no listen_port"
if ! curl -sS --noproxy '*' --max-time 10 "http://127.0.0.1:$lport/bs-ssh-e2e-forward" >"$out" 2>"$err"; then
	fail "request through the local forward"
fi
has bs-ssh-e2e-ok "local forward response"
call exec_run command='grep -c -x -F /bs-ssh-e2e-forward /tmp/bs-ssh-e2e-fwd.log'
has '"stdout":"1\n"' "local forward request count"
echo "ok   forward_open: 127.0.0.1:$lport -> container 127.0.0.1:$cport"

# HTTP proxy through the client: 127.0.0.1:$hport is this machine's server, unreachable from the
# container except through the proxy (exec_run sets HTTP_PROXY).
call exec_run command="curl -sS --max-time 10 http://127.0.0.1:$hport/bs-ssh-e2e-proxy"
has '"exit_code":0' "curl through the proxy"
has '"stdout":"bs-ssh-e2e-ok\n"' "curl through the proxy"
[ "$(count "$T/host.log" /bs-ssh-e2e-proxy)" = 1 ] || fail "proxy request count: $(cat "$T/host.log")"
call proxy_status
has_re "\"port\":$hport,\"reason\":\"connection established\",\"result\":\"allowed\"" proxy_status
echo "ok   proxy: container curl -> 127.0.0.1:$hport, proxy_status allowed"

"$client" session stop --session "$sess" >"$out" 2>"$err" || fail "session stop"
sess=
current=
echo "ok   session stop"

if [ -z "$library" ]; then
	echo "skip remote-dns: no DNS adapter given"
	exit 0
fi

# remote-dns: the adapter relays getaddrinfo to this machine. The names have a fixed result here, as in
# the internal/remotedns tests: localhost. (with the dot, which the adapter does not leave to the
# target's own resolver as it does localhost) resolves to 127.0.0.1 from /etc/hosts, and
# missing.invalid does not resolve (RFC 6761). dns_status shows that both lookups reached the bridge.
# getent ahosts calls getaddrinfo; getent hosts calls gethostbyname2, which the adapter does not hook.
dns_sess=bssshe2e-dns
current=$dns_sess
if ! "$client" session start --detach --session "$dns_sess" --remote-dns -- \
	ssh -F "$T/ssh_config" -T "$host_alias" "$path" --mcp --remote-dns --remote-dns-library "$library" >"$out" 2>"$err"; then
	fail "session start --remote-dns"
fi
call sys_get_info
has '"remote_dns":true' "sys_get_info remote_dns"

# Without the adapter's socket, the container itself cannot resolve names.
call exec_run --json - <<'EOF'
{"command": "getent ahosts example.com", "env": {"BACKSCRATCHER_DNS_SOCKET": ""}}
EOF
has_re '"exit_code":[1-9]' "getent without remote-dns"

call exec_run command='getent ahostsv4 localhost.'
has '"exit_code":0' "getent ahostsv4 localhost."
has '127.0.0.1' "getent ahostsv4 localhost."
call exec_run command='getent ahosts missing.invalid'
has_re '"exit_code":[1-9]' "getent ahosts missing.invalid"
call dns_status
has_re '"family":"ipv4","name":"localhost\.","reason":"resolved","result":"resolved"' dns_status
has_re '"family":"any","name":"missing\.invalid","reason":"[^"]*","result":"(not_found|failed)"' dns_status
echo "ok   remote-dns: getaddrinfo in the container resolved on this machine (dns_status)"

"$client" session stop --session "$dns_sess" >"$out" 2>"$err" || fail "session stop --remote-dns"
dns_sess=
current=
echo "ok   all"
