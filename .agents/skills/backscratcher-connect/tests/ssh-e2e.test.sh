#!/bin/sh
# End-to-end test over SSH: an Oracle Linux 10 container runs sshd on a free port of 127.0.0.1, the skill's
# detect.sh, deploy.sh, status.sh and probe.sh run over that route (deploy.sh and status.sh also with
# --persistent, and uninstall.sh only with it; the SSH connections of detect.sh, deploy.sh and probe.sh are counted: five
# at most for a first deployment, four for an up-to-date target), and backscratcher session start
# (the bridge relay) calls sys_get_info, exec_run, fs_write, fs_read, transfer_push, env_init,
# forward_open (a local forward) and the HTTP proxy through the client (with proxy_status).
# A session with --reconnect then loses its ssh process (killed) and must serve calls again, with the last
# env_init applied again and the local audit log (--log-file) recording the reconnect; this check does not
# depend on the DNS adapter and fails, never skips, when pgrep is missing.
# With a remote DNS adapter, a second session with --remote-dns checks that getaddrinfo in the
# container returns the result resolved on this machine (dns_status records the lookups).
# probe.sh also checks --args-b64 over direct SSH to zsh (Oracle Linux 10) and dash (Debian 13),
# and over nested SSH within those containers: one relay (bash to zsh, dash to dash) and two relays
# (bash to zsh to zsh, dash to dash to dash). Debian is used because the Oracle Linux 10 repositories
# have no dash. A nested route enters the same container as another account over 127.0.0.1, so no
# extra container or network is needed.
# The same binary is the client, so the host must be Linux amd64 or arm64 (the image runs the host
# architecture). The SSH key, the known_hosts file and the ssh configuration are created in a temporary
# directory and passed with ssh -F, so the user's ~/.ssh is neither read nor changed.
# Usage: ssh-e2e.test.sh BACKSCRATCHER_LINUX [DNS_ADAPTER]
#   DNS_ADAPTER  libbackscratcher_dns-linux-<arch>.so for the host architecture (make dns-lib).
#                Without it, the remote DNS check is skipped.
# Environment:
#   BACKSCRATCHER_TEST_RUNTIME  container command, docker (default) or podman
#   BACKSCRATCHER_TEST_IMAGE    base image (default docker.io/library/oraclelinux:10)
#   BACKSCRATCHER_TEST_DEBIAN_IMAGE  base image for dash (default docker.io/library/debian:13)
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
for c in "$runtime" ssh ssh-keygen python3 curl pgrep; do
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
debian_base=${BACKSCRATCHER_TEST_DEBIAN_IMAGE:-docker.io/library/debian:13}
image=bs-ssh-e2e:ol10
debian_image=bs-ssh-e2e:debian13
name=bs-ssh-e2e-$$
debian_name=$name-debian
host_alias=bs-ssh-e2e
zsh_alias=bs-ssh-e2e-zsh
dash_alias=bs-ssh-e2e-dash
ol_hop=bs-ssh-e2e-ol-hop
debian_hop=bs-ssh-e2e-debian-hop
inner_alias=bs-ssh-e2e-target
hop2_alias=bs-ssh-e2e-hop2
final_alias=bs-ssh-e2e-final
sess=bssshe2e
dns_sess=
rc_sess=
listener=
# No spaces in the path: BACKSCRATCHER_SSH_OPTS is split into words.
T=$(mktemp -d /tmp/bs-ssh-e2e.XXXXXX)
# The local audit log of the sessions started here goes to the temporary directory, not the user's own.
XDG_STATE_HOME=$T/state
export XDG_STATE_HOME
export BACKSCRATCHER_SESSION_DIR="$T/sessions"
mkdir -m 700 "$BACKSCRATCHER_SESSION_DIR"
out=$T/out
err=$T/err

cleanup() {
	for s in "$sess" "$dns_sess" "$rc_sess"; do
		[ -n "$s" ] || continue
		"$client" session stop --session "$s" >/dev/null 2>&1 || true
	done
	if [ -n "$listener" ]; then
		kill "$listener" 2>/dev/null || true
	fi
	"$runtime" rm -f "$name" "$debian_name" >/dev/null 2>&1 || true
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

# Each image has a separate account for the hop and the destination of the nested route.
printf 'FROM %s\n' "$base" >"$T/Containerfile.ol"
cat >>"$T/Containerfile.ol" <<'EOF'
RUN dnf -y install openssh-server openssh-clients zsh && dnf clean all && ssh-keygen -A \
    && useradd -m -s /bin/bash e2e && useradd -m -s /bin/zsh e2e-zsh \
    && useradd -m -s /bin/bash e2e-hop && useradd -m -s /bin/zsh e2e-hop2
EOF
printf 'FROM %s\n' "$debian_base" >"$T/Containerfile.debian"
cat >>"$T/Containerfile.debian" <<'EOF'
RUN apt-get update && apt-get install -y --no-install-recommends openssh-server openssh-client dash \
    && rm -rf /var/lib/apt/lists/* && ssh-keygen -A && mkdir -p /run/sshd \
    && useradd -m -s /bin/dash e2e-dash && useradd -m -s /bin/dash e2e-hop \
    && useradd -m -s /bin/dash e2e-hop2
EOF
"$runtime" build -q -t "$image" - <"$T/Containerfile.ol" >/dev/null
"$runtime" build -q -t "$debian_image" - <"$T/Containerfile.debian" >/dev/null

# --dns 127.0.0.1: nothing answers DNS in the container, so names resolve only through remote-dns.
start_container() {
	"$runtime" run -d --name "$1" --dns 127.0.0.1 -p 127.0.0.1::22 "$2" /usr/sbin/sshd -D -e >/dev/null || return 1
	"$runtime" port "$1" 22/tcp | sed -n 's/^127\.0\.0\.1:\([0-9][0-9]*\)$/\1/p' | head -n 1
}
port=$(start_container "$name" "$image") || fail "start Oracle Linux container"
[ -n "$port" ] || fail "no published port for Oracle Linux sshd"
debian_port=$(start_container "$debian_name" "$debian_image") || fail "start Debian container"
[ -n "$debian_port" ] || fail "no published port for Debian sshd"
# shellcheck disable=SC2016 # the container shell expands the variables
for container in "$name" "$debian_name"; do
	echo "image: $("$runtime" exec "$container" sh -c '. /etc/os-release; echo "$PRETTY_NAME, $(uname -m)"')"
done
echo "sshd: $("$runtime" exec "$name" rpm -q openssh-server), 127.0.0.1:$port"
echo "sshd: $("$runtime" exec "$debian_name" dpkg-query -W openssh-server), 127.0.0.1:$debian_port"

ssh-keygen -q -t ed25519 -N '' -C bs-ssh-e2e -f "$T/id_ed25519"
ssh-keygen -q -t ed25519 -N '' -C bs-ssh-e2e-hop -f "$T/id_hop"

authorize_key() {
	# shellcheck disable=SC2016 # positional parameters belong to the container shell
	"$runtime" exec -i "$1" sh -c '
		dir=/home/$1/.ssh
		install -d -m 700 -o "$1" -g "$1" "$dir" &&
		cat >>"$dir/authorized_keys" && chown "$1:$1" "$dir/authorized_keys" &&
		chmod 600 "$dir/authorized_keys"
	' sh "$2" <"$3"
}

read_hostkey() {
	"$runtime" exec "$1" cat /etc/ssh/ssh_host_ed25519_key.pub | cut -d' ' -f1,2
}

# ssh_host ALIAS PORT USER SSH_DIR writes one entry to the SSH configuration.
ssh_host() {
	cat <<EOF
Host $1
	HostName 127.0.0.1
	Port $2
	User $3
	IdentityFile "$4/id_ed25519"
	IdentitiesOnly yes
	IdentityAgent none
	HostKeyAlias $1
	UserKnownHostsFile "$4/known_hosts"
	GlobalKnownHostsFile /dev/null
	StrictHostKeyChecking yes
	BatchMode yes
	ConnectTimeout 10
EOF
}

setup_hop() {
	authorize_key "$1" e2e-hop "$T/id_ed25519.pub"
	authorize_key "$1" "$2" "$T/id_hop.pub"
	# remote.sh supplies the same -F path at each hop. Inside the container it selects the
	# loopback target, using the hop account's test key and known_hosts.
	# shellcheck disable=SC2016 # positional parameters belong to the container shell
	ssh_host "$inner_alias" 22 "$2" /home/e2e-hop/.ssh |
		"$runtime" exec -i "$1" sh -c 'install -d -m 755 "$1" && cat >"$1/ssh_config"' sh "$T"
	# shellcheck disable=SC2016 # positional parameters belong to the container shell
	"$runtime" exec -i "$1" sh -c '
		dir=/home/e2e-hop/.ssh
		install -m 600 -o e2e-hop -g e2e-hop /dev/null "$dir/id_ed25519" &&
		cat >"$dir/id_ed25519" &&
		printf "%s %s\n" "$1" "$2" >"$dir/known_hosts"
	' sh "$inner_alias" "$3" <"$T/id_hop"
}

# setup_hop2 CONTAINER HOP2_USER TARGET_USER HOSTKEY adds the second relay. The route uses the same -F
# path at every hop, so the file in the container gets one alias per hop: e2e-hop reaches HOP2_USER and
# HOP2_USER reaches TARGET_USER, each with its own copy of the test key and known_hosts.
setup_hop2() {
	authorize_key "$1" "$2" "$T/id_hop.pub"
	# shellcheck disable=SC2016 # positional parameters belong to the container shell
	{
		ssh_host "$hop2_alias" 22 "$2" /home/e2e-hop/.ssh
		ssh_host "$final_alias" 22 "$3" "/home/$2/.ssh"
	} | "$runtime" exec -i "$1" sh -c 'cat >>"$1/ssh_config"' sh "$T"
	# shellcheck disable=SC2016 # positional parameters belong to the container shell
	"$runtime" exec -i "$1" sh -c '
		printf "%s %s\n" "$1" "$3" >>/home/e2e-hop/.ssh/known_hosts &&
		dir=/home/$2/.ssh &&
		install -m 600 -o "$2" -g "$2" /dev/null "$dir/id_ed25519" &&
		cat >"$dir/id_ed25519" &&
		printf "%s %s\n" "$4" "$3" >"$dir/known_hosts" &&
		chown "$2:$2" "$dir/known_hosts"
	' sh "$hop2_alias" "$2" "$4" "$final_alias" <"$T/id_hop"
}

authorize_key "$name" e2e "$T/id_ed25519.pub"
authorize_key "$name" e2e-zsh "$T/id_ed25519.pub"
authorize_key "$debian_name" e2e-dash "$T/id_ed25519.pub"
hostkey=$(read_hostkey "$name")
debian_hostkey=$(read_hostkey "$debian_name")
[ -n "$hostkey" ] && [ -n "$debian_hostkey" ] || fail "read container SSH host keys"
setup_hop "$name" e2e-zsh "$hostkey"
setup_hop "$debian_name" e2e-dash "$debian_hostkey"
setup_hop2 "$name" e2e-hop2 e2e-zsh "$hostkey"
setup_hop2 "$debian_name" e2e-hop2 e2e-dash "$debian_hostkey"
{
	for alias in "$host_alias" "$zsh_alias" "$ol_hop"; do
		printf '%s %s\n' "$alias" "$hostkey"
	done
	for alias in "$dash_alias" "$debian_hop"; do
		printf '%s %s\n' "$alias" "$debian_hostkey"
	done
} >"$T/known_hosts"
{
	ssh_host "$host_alias" "$port" e2e "$T"
	ssh_host "$zsh_alias" "$port" e2e-zsh "$T"
	ssh_host "$ol_hop" "$port" e2e-hop "$T"
	ssh_host "$dash_alias" "$debian_port" e2e-dash "$T"
	ssh_host "$debian_hop" "$debian_port" e2e-hop "$T"
} >"$T/ssh_config"
BACKSCRATCHER_SSH_OPTS="-F $T/ssh_config -o BatchMode=yes"
export BACKSCRATCHER_SSH_OPTS

wait_for_ssh() {
	i=0
	until ssh -F "$T/ssh_config" -T "$1" true >"$out" 2>"$err"; do
		i=$((i + 1))
		[ "$i" -lt 30 ] || fail "ssh to $1"
		sleep 1
	done
}
wait_for_ssh "$host_alias"
wait_for_ssh "$dash_alias"
echo "ok   ssh"

# A copy of the skill with bin/ holding the client binary (and the adapter), as make dist would leave it.
mkdir "$T/skill" "$T/skill/bin"
cp -R "$skill/scripts" "$T/skill/"
cp "$client" "$T/skill/bin/backscratcher-linux-$goarch"
[ -z "$adapter" ] || cp "$adapter" "$T/skill/bin/libbackscratcher_dns-linux-$goarch.so"
version=$("$client" --version | sed -n 's/^backscratcher //p' | head -n 1)
echo "$version" >"$T/skill/bin/VERSION"
scripts=$T/skill/scripts

# counted COMMAND... runs a skill script with an ssh wrapper (BACKSCRATCHER_SSH) that adds one line to
# $T/ssh-calls per connection and then runs ssh (the host name is not logged: a command has several lines). The session of backscratcher does not use it.
cat >"$T/ssh-count" <<'EOF'
#!/bin/sh
echo call >>"${SSH_COUNT_FILE:?}"
exec ssh "$@"
EOF
chmod +x "$T/ssh-count"
counted() {
	(
		BACKSCRATCHER_SSH=$T/ssh-count SSH_COUNT_FILE=$T/ssh-calls
		export BACKSCRATCHER_SSH SSH_COUNT_FILE
		"$@"
	)
}
ssh_calls() { grep -c . "$T/ssh-calls" || true; }
# at_most WHAT LIMIT fails when the counted connections exceed LIMIT.
at_most() {
	n=$(ssh_calls)
	if [ "$n" -gt "$2" ]; then
		echo "--- ssh connections ---" >&2
		cat "$T/ssh-calls" >&2
		fail "$1 used $n SSH connections, at most $2 allowed"
	fi
	echo "ok   $1: $n SSH connections (at most $2)"
}
: >"$T/ssh-calls"

if ! counted "$scripts/detect.sh" "$host_alias" >"$out" 2>"$err"; then
	fail "detect.sh"
fi
[ "$(cat "$out")" = "linux-$goarch" ] || fail "detect.sh: expected linux-$goarch"
echo "ok   detect.sh: linux-$goarch"

deploy_target() {
	if ! counted "$scripts/deploy.sh" "$1" "linux-$goarch" >"$out" 2>"$err"; then
		fail "deploy.sh on $1"
	fi
	deployed_path=$(tail -n 1 "$out" | sed -n 's/^\(deployed\|up to date\): \([^ ]*\) (version .*/\2/p')
	[ -n "$deployed_path" ] || fail "deploy.sh on $1: no destination path"
}
deploy_target "$host_alias"
path=$deployed_path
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

if ! counted "$scripts/probe.sh" "$host_alias" "$path" >"$out" 2>"$err"; then
	fail "probe.sh"
fi
has 'OK: ' probe.sh
has 'sys_get_info' probe.sh
echo "ok   probe.sh"
at_most "detect.sh, deploy.sh and probe.sh of a first deployment" 5

# Again on the deployed target: nothing is sent, so one connection less.
: >"$T/ssh-calls"
counted "$scripts/detect.sh" "$host_alias" >"$out" 2>"$err" || fail "detect.sh (second run)"
deploy_target "$host_alias"
[ "$deployed_path" = "$path" ] || fail "deploy.sh (second run): $deployed_path instead of $path"
grep -q '^up to date: ' "$out" || fail "deploy.sh (second run): not up to date"
counted "$scripts/probe.sh" "$host_alias" "$path" >"$out" 2>"$err" || fail "probe.sh (second run)"
at_most "detect.sh, deploy.sh and probe.sh of an up-to-date target" 4

# --persistent: only .local/bin/backscratcher in the home directory is used, and status.sh and uninstall.sh
# --persistent look only there.
if ! "$scripts/deploy.sh" --persistent "$host_alias" "linux-$goarch" >"$out" 2>"$err"; then
	fail "deploy.sh --persistent"
fi
grep -q '^deployed: .local/bin/backscratcher (version ' "$out" || fail "deploy.sh --persistent: not installed at .local/bin/backscratcher"
echo "ok   deploy.sh --persistent: .local/bin/backscratcher"
if ! BACKSCRATCHER_BRIDGE=$client "$scripts/status.sh" --persistent "$host_alias" >"$out" 2>"$err"; then
	fail "status.sh --persistent"
fi
has 'target: .local/bin/backscratcher (version' "status.sh --persistent"
has 'status: consistent' "status.sh --persistent"
echo "ok   status.sh --persistent"
if ! "$scripts/uninstall.sh" --persistent "$host_alias" >"$out" 2>"$err"; then
	fail "uninstall.sh --persistent"
fi
has 'removed: .local/bin/backscratcher' "uninstall.sh --persistent"
if "$scripts/status.sh" --persistent "$host_alias" >"$out" 2>"$err"; then
	fail "status.sh --persistent after uninstall.sh --persistent: the binary is still there"
fi
echo "ok   uninstall.sh --persistent"

# An option value with a space, a double quote, a single quote, a dollar sign and a backslash must reach
# backscratcher unchanged through the login shells on the route. probe.sh passes it with
# --args-b64, made by the local backscratcher (the same binary). sys_get_info lists the allowed paths.
# shellcheck disable=SC2016 # the dollar sign must stay literal
odd='/tmp/e2e probe "q" it'\''s $HOME \x'
# check_option CASE ROUTE PATH checks the exact value reported by sys_get_info.
check_option() {
	if ! BACKSCRATCHER_PROBE_INFO=1 BACKSCRATCHER_BRIDGE=$client \
		"$scripts/probe.sh" "$2" "$3" --allow-path "$odd" >"$out" 2>"$err"; then
		fail "$1: probe.sh with an option value that needs quoting"
	fi
	has 'OK: ' "$1: probe.sh with sys_get_info"
	if ! sed -n '/^sys_get_info:$/{n;p;}' "$out" | ODD=$odd python3 -c '
import json, os, sys
r = json.loads(sys.stdin.readline())
c = r["result"]
info = c.get("structuredContent") or json.loads(c["content"][0]["text"])
want = "Writable paths: " + os.environ["ODD"]
sys.exit(0 if want in info.get("restrictions", []) else 1)
'; then
		fail "$1: sys_get_info does not report --allow-path unchanged"
	fi
	echo "ok   $1: probe.sh (--args-b64) delivers --allow-path unchanged"
}

# Check the configured login shells before exercising their command evaluation.
check_login_shell() {
	# shellcheck disable=SC2016 # SHELL is set by sshd on the destination
	"$scripts/remote.sh" "$1" 'printf "%s\n" "${SHELL##*/}"' >"$out" 2>"$err" ||
		fail "read login shell on $1"
	[ "$(cat "$out")" = "$2" ] || fail "expected login shell $2 on $1"
}

# check_route CASE ROUTE SHELL deploys and checks option delivery over one route.
check_route() {
	check_login_shell "$2" "$3"
	deploy_target "$2"
	check_option "$1" "$2" "$deployed_path"
}

check_login_shell "$host_alias" bash
check_option "S1 direct bash" "$host_alias" "$path"
# The remaining routes exercise option delivery only. The deployed adapter above serves S1.
rm -f "$T/skill/bin/libbackscratcher_dns-linux-$goarch.so"
check_route "S2 direct zsh" "$zsh_alias" zsh
check_route "S3 direct dash" "$dash_alias" dash
check_login_shell "$ol_hop" bash
check_route "S4 nested bash to zsh" "$ol_hop,$inner_alias" zsh
check_login_shell "$debian_hop" dash
check_route "S5 nested dash to dash" "$debian_hop,$inner_alias" dash
# Two relays: the relay shells are checked as well as the target's.
check_login_shell "$ol_hop,$hop2_alias" zsh
check_route "S6 nested bash to zsh to zsh" "$ol_hop,$hop2_alias,$final_alias" zsh
check_login_shell "$debian_hop,$hop2_alias" dash
check_route "S7 nested dash to dash to dash" "$debian_hop,$hop2_alias,$final_alias" dash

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
	ssh -F "$T/ssh_config" -T "$host_alias" "$path" --mcp --allow-write --permit-proxy --permit-forward-local >"$out" 2>"$err"; then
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
touch -d '@1600000000' "$T/blob"
mod_time=$(stat -c %Y "$T/blob")
sum=$(sha256sum "$T/blob" | cut -d' ' -f1)
call transfer_push local_path="$T/blob" remote_path=/tmp/bs-ssh-e2e-blob
has '"bytes":1048576' transfer_push
call exec_run command='sha256sum /tmp/bs-ssh-e2e-blob'
has "\"stdout\":\"$sum  /tmp/bs-ssh-e2e-blob\\n\"" "transfer_push SHA-256"
call exec_run command='stat -c %Y /tmp/bs-ssh-e2e-blob'
has "\"stdout\":\"$mod_time\\n\"" "transfer_push modification time"
echo "ok   transfer_push: 1 MiB, sha256 $sum, modification time $mod_time"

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

# Reconnect: --reconnect starts the ssh command again when the connection is lost. Killing the ssh process of
# the session is the loss. The last env_init is called again, and the local audit log records the reconnect.
rc_sess=bssshe2e-rc
current=$rc_sess
if ! "$client" session start --detach --session "$rc_sess" --reconnect --reconnect-timeout 60s \
	--log-file "$T/audit-rc.log" -- \
	ssh -F "$T/ssh_config" -T "$host_alias" "$path" --mcp --allow-write >"$out" 2>"$err"; then
	fail "session start --reconnect"
fi
rc_pid=$(sed -n 's/.*"pid":\([0-9][0-9]*\).*/\1/p' "$out" | head -n 1)
[ -n "$rc_pid" ] || fail "session start --reconnect: no pid in the state"
call env_init command='export BS_SSH_E2E_RC=kept-over-reconnect'
has '"applied":true' "env_init before the reconnect"
old_ssh=$(pgrep -P "$rc_pid" -x ssh | head -n 1) || true
[ -n "$old_ssh" ] || fail "reconnect: no ssh process under the session (pid $rc_pid)"
kill -KILL "$old_ssh"
i=0
until "$client" call sys_get_info --session "$rc_sess" --quiet >"$out" 2>"$err"; do
	i=$((i + 1))
	[ "$i" -lt 90 ] || fail "reconnect: calls did not work again within 90 seconds"
	sleep 1
done
has '"user":"e2e"' "sys_get_info after the reconnect"
new_ssh=$(pgrep -P "$rc_pid" -x ssh | head -n 1) || true
[ -n "$new_ssh" ] && [ "$new_ssh" != "$old_ssh" ] || fail "reconnect: the ssh process was not started again ($old_ssh, $new_ssh)"
# shellcheck disable=SC2016
call exec_run command='printf %s "$BS_SSH_E2E_RC"'
has '"stdout":"kept-over-reconnect"' "env_init applied again after the reconnect"
"$client" session status --session "$rc_sess" >"$out" 2>"$err" || fail "session status after the reconnect"
has '"state":"ready"' "session status after the reconnect"
"$client" session logs --session "$rc_sess" >"$out" 2>"$err" || fail "session logs"
has 'reconnected to the target' "session logs"
cat "$T"/audit-rc-*.log >"$out" 2>"$err" || fail "no local audit log"
has_re '"operation":"reconnect".*"is_error":false' "local audit log"
has_re '"operation":"disconnect".*"reason":"lost"' "local audit log"
"$client" session stop --session "$rc_sess" >"$out" 2>"$err" || fail "session stop --reconnect"
rc_sess=
current=
echo "ok   reconnect: ssh killed (pid $old_ssh), calls work again over a new ssh (pid $new_ssh), env_init applied again, audit log"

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
	ssh -F "$T/ssh_config" -T "$host_alias" "$path" --mcp --allow-write --remote-dns --remote-dns-library "$library" >"$out" 2>"$err"; then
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
