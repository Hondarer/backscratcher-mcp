#!/bin/sh
# Measures how much of a slow SSH link a local port forward gets while a file transfer runs in the
# same direction. A container (Oracle Linux 10 by default) runs sshd on a free port of 127.0.0.1.
# backscratcher session start --detach reaches it through an SSH ProxyCommand relay that limits both
# directions to RATE bytes per second. Then transfer_push (64 MiB, parallel 4) and a sender through a
# local forward (forward_open) to a sink in the container run together. The sink reads all the time.
# The script prints lines about the environment and its progress, and the result in one line:
#   share: rate=... link=... fwdbytes=... forward=...% seconds=... size_mib=... parallel=4 compress=... forward_data=...
# link is the bytes the relay passed from this machine to the container, and fwdbytes is the
# bytes the sink received, both from the start of the transfer to about one second after its end
# (only the sender runs in that second, so a short transfer gives a slightly larger forward).
# seconds is the time of the transfer alone. forward is the ratio of fwdbytes to link. link
# includes the overhead of SSH and the channel, and fwdbytes is counted after decompression,
# so set BACKSCRATCHER_TEST_COMPRESS=off to read forward as a share of the link.
# The SSH key, the known_hosts file and the SSH configuration are created in a temporary directory
# and passed with ssh -F, so the user's ~/.ssh is neither read nor changed.
# Usage: measure-forward-share.sh BACKSCRATCHER_LINUX [RATE]
#   BACKSCRATCHER_LINUX  Linux binary of this host's architecture (make build writes dist/backscratcher)
#   RATE                 link speed in bytes per second, with an optional K, M, KiB or MiB suffix
#                        (default 1MiB). 0 means unlimited: the relay passes bytes as fast as it can,
#                        which measures the throughput of a fast link
# Environment:
#   BACKSCRATCHER_TEST_RUNTIME  container command, podman (default) or docker
#   BACKSCRATCHER_TEST_IMAGE    base image (default docker.io/library/oraclelinux:10)
#   BACKSCRATCHER_TEST_SIZE_MIB size of the transferred file in MiB (default 64)
#   BACKSCRATCHER_TEST_COMPRESS --compress level passed to session start: off, fastest, default or
#                               better (default: the bridge's default). When set, a line "compression: ..."
#                               with the compression totals of session status follows the share line
#   BACKSCRATCHER_TEST_FORWARD_DATA data the forward sender writes: zero (default, zeros) or text
#                               (log-like text, which compresses about 4:1; the transferred file is
#                               random in both cases)
set -eu

usage() {
	echo "usage: measure-forward-share.sh BACKSCRATCHER_LINUX [RATE]" >&2
	exit 2
}

[ $# -eq 1 ] || [ $# -eq 2 ] || usage
client=$1
rate_arg=${2:-1MiB}
if [ ! -f "$client" ] || [ ! -x "$client" ]; then
	echo "not an executable file: $client" >&2
	exit 1
fi
case $rate_arg in
*[!0-9KMiB]* | '') usage ;;
esac
digits=${rate_arg%%[!0-9]*}
unit=${rate_arg#"$digits"}
[ -n "$digits" ] || usage
case $unit in
'') rate=$digits ;;
K | KiB) rate=$((digits * 1024)) ;;
M | MiB) rate=$((digits * 1048576)) ;;
*) usage ;;
esac
[ "$rate" -ge 0 ] || usage
size_mib=${BACKSCRATCHER_TEST_SIZE_MIB:-64}
case $size_mib in
'' | *[!0-9]* | 0) usage ;;
esac
case $(uname -s) in
Linux) ;;
*)
	echo "the Linux binary must run on the host; got $(uname -s)" >&2
	exit 1
	;;
esac
runtime=${BACKSCRATCHER_TEST_RUNTIME:-podman}
case $runtime in
docker | podman) ;;
*)
	echo "BACKSCRATCHER_TEST_RUNTIME must be docker or podman" >&2
	exit 2
	;;
esac
for c in "$runtime" ssh ssh-keygen python3; do
	if ! command -v "$c" >/dev/null 2>&1; then
		echo "$c is not on PATH" >&2
		exit 1
	fi
done
client=$(cd "$(dirname "$client")" && pwd)/$(basename "$client")

base=${BACKSCRATCHER_TEST_IMAGE:-docker.io/library/oraclelinux:10}
image=bs-measure:ol10
name=bs-measure-$$
host_alias=bs-measure
sess=bsmeasure
sink_port=18080
T=$(mktemp -d /tmp/bs-measure.XXXXXX)
export BACKSCRATCHER_SESSION_DIR="$T/sessions"
mkdir -m 700 "$BACKSCRATCHER_SESSION_DIR"
out=$T/out
err=$T/err
sender=
started=

cleanup() {
	if [ -n "$sender" ]; then
		kill "$sender" 2>/dev/null || true
	fi
	if [ -n "$started" ]; then
		"$client" session stop --session "$sess" >/dev/null 2>&1 || true
	fi
	"$runtime" rm -f "$name" >/dev/null 2>&1 || true
	rm -rf "$T"
}
trap cleanup EXIT
trap 'exit 1' HUP INT TERM

fail() {
	echo "FAIL: $*" >&2
	for f in "$err" "$out"; do
		if [ -s "$f" ]; then
			echo "--- $(basename "$f") ---" >&2
			cat "$f" >&2
		fi
	done
	if [ -n "$started" ]; then
		echo "--- session log ---" >&2
		"$client" session logs --session "$sess" >&2 || true
	fi
	exit 1
}

call() {
	t=$1
	shift
	if ! "$client" call "$t" --session "$sess" --quiet "$@" >"$out" 2>"$err"; then
		fail "call $t"
	fi
}

echo "host: $(uname -m)"
echo "client: $("$client" --version)"
echo "rate: $rate bytes/s (0 = unlimited), file: $size_mib MiB"

printf 'FROM %s\n' "$base" >"$T/Containerfile"
cat >>"$T/Containerfile" <<'EOF'
RUN dnf -y install openssh-server python3 && dnf clean all && ssh-keygen -A && useradd -m -s /bin/bash e2e
EOF
"$runtime" build -q -t "$image" - <"$T/Containerfile" >/dev/null || fail "build the image"
"$runtime" run -d --name "$name" -p 127.0.0.1::22 "$image" /usr/sbin/sshd -D -e >/dev/null || fail "start the container"
port=$("$runtime" port "$name" 22/tcp | sed -n 's/^127\.0\.0\.1:\([0-9][0-9]*\)$/\1/p' | head -n 1)
[ -n "$port" ] || fail "no published port for sshd"
echo "sshd: $("$runtime" exec "$name" rpm -q openssh-server), 127.0.0.1:$port"

ssh-keygen -q -t ed25519 -N '' -C bs-measure -f "$T/id_ed25519"
# shellcheck disable=SC2016 # positional parameters belong to the container shell
"$runtime" exec -i "$name" sh -c '
	dir=/home/e2e/.ssh
	install -d -m 700 -o e2e -g e2e "$dir" &&
	cat >"$dir/authorized_keys" && chown e2e:e2e "$dir/authorized_keys" && chmod 600 "$dir/authorized_keys"
' <"$T/id_ed25519.pub"
hostkey=$("$runtime" exec "$name" cat /etc/ssh/ssh_host_ed25519_key.pub | cut -d' ' -f1,2)
[ -n "$hostkey" ] || fail "read the SSH host key"
printf '%s %s\n' "$host_alias" "$hostkey" >"$T/known_hosts"

# The relay: a ProxyCommand that copies stdin to the TCP port and back, each direction at no more
# than rate bytes per second. It writes the bytes passed (up: ssh to sshd, down: sshd to ssh) to
# the stats file twice a second.
cat >"$T/relay.py" <<'EOF'
import os, socket, sys, threading, time

rate, host, port, stats = int(sys.argv[1]), sys.argv[2], int(sys.argv[3]), sys.argv[4]
sock = socket.create_connection((host, port))
sock.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
count = {"up": 0, "down": 0}

def pump(read, write, key):
    start, sent = time.monotonic(), 0
    while True:
        data = read(4096)
        if not data:
            return
        write(data)
        sent += len(data)
        count[key] = sent
        delay = start + sent / rate - time.monotonic() if rate > 0 else 0
        if delay > 0:
            time.sleep(delay)

def up():
    pump(lambda n: os.read(0, n), sock.sendall, "up")
    try:
        sock.shutdown(socket.SHUT_WR)
    except OSError:
        pass

def down():
    pump(sock.recv, lambda d: os.write(1, d), "down")
    os._exit(0)

def report():
    while True:
        with open(stats + ".tmp", "w") as f:
            f.write("%d %d\n" % (count["up"], count["down"]))
        os.replace(stats + ".tmp", stats)
        time.sleep(0.5)

for fn in (up, down, report):
    threading.Thread(target=fn, daemon=True).start()
threading.Event().wait()
EOF

# The sink in the container receives the forward's data all the time and records the byte count.
cat >"$T/sink.py" <<'EOF'
import os, socket, sys, threading, time

srv = socket.socket()
srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
srv.bind(("127.0.0.1", int(sys.argv[1])))
srv.listen(1)
count = [0]

def report():
    while True:
        with open(sys.argv[2] + ".tmp", "w") as f:
            f.write("%d\n" % count[0])
        os.replace(sys.argv[2] + ".tmp", sys.argv[2])
        time.sleep(0.2)

threading.Thread(target=report, daemon=True).start()
conn, _ = srv.accept()
while True:
    data = conn.recv(65536)
    if not data:
        break
    count[0] += len(data)
time.sleep(0.5)
EOF

# The sender on this machine writes zeros (or log-like text) to the local end of the forward until it
# is killed.
cat >"$T/sender.py" <<'EOF'
import random, socket, sys

s = socket.create_connection(("127.0.0.1", int(sys.argv[1])))
if sys.argv[2] == "text":
    r = random.Random(1)
    lines = []
    while sum(len(x) for x in lines) < 65536:
        lines.append("2026-12-17T%02d:%02d:%02d.%03dZ web%02d nginx[%d]: GET /api/v1/items/%d?page=%d HTTP/1.1 200 %d\n" % (
            r.randrange(24), r.randrange(60), r.randrange(60), r.randrange(1000), r.randrange(8),
            r.randrange(65536), r.randrange(100000), r.randrange(100), r.randrange(100000)))
    chunk = "".join(lines).encode()[:65536]
else:
    chunk = bytes(65536)
while True:
    s.sendall(chunk)
EOF

{
	cat <<EOF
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
	ConnectTimeout 20
	ProxyCommand python3 "$T/relay.py" $rate %h %p "$T/link.stat"
EOF
} >"$T/ssh_config"

compress=${BACKSCRATCHER_TEST_COMPRESS:-}
case $compress in
'' | off | fastest | default | better) ;;
*)
	echo "BACKSCRATCHER_TEST_COMPRESS must be off, fastest, default or better" >&2
	exit 2
	;;
esac
forward_data=${BACKSCRATCHER_TEST_FORWARD_DATA:-zero}
case $forward_data in
zero | text) ;;
*)
	echo "BACKSCRATCHER_TEST_FORWARD_DATA must be zero or text" >&2
	exit 2
	;;
esac

i=0
until ssh -F "$T/ssh_config" -T "$host_alias" true >"$out" 2>"$err"; do
	i=$((i + 1))
	[ "$i" -lt 30 ] || fail "ssh to the container"
	sleep 1
done
echo "ok   ssh through the relay"

"$runtime" cp "$client" "$name:/usr/local/bin/backscratcher" || fail "copy the binary"
"$runtime" exec "$name" chmod 755 /usr/local/bin/backscratcher
"$runtime" exec -i "$name" sh -c 'cat >/tmp/sink.py' <"$T/sink.py"
"$runtime" exec -d "$name" python3 /tmp/sink.py "$sink_port" /tmp/sink.count >/dev/null

compress_args=
if [ -n "$compress" ]; then
	compress_args="--compress $compress"
fi
# shellcheck disable=SC2086 # compress_args is empty or two words
if ! "$client" session start --detach --session "$sess" $compress_args \
	--forward-local-allow-host "127.0.0.1:$sink_port" -- \
	ssh -F "$T/ssh_config" -T "$host_alias" /usr/local/bin/backscratcher --mcp --allow-write --permit-forward-local >"$out" 2>"$err"; then
	fail "session start"
fi
started=1
echo "ok   session start"

call forward_open direction=local host=127.0.0.1 port="$sink_port"
lport=$(sed -n 's/.*"listen_port":\([0-9][0-9]*\).*/\1/p' "$out")
[ -n "$lport" ] || fail "forward_open: no listen_port"

head -c "$((size_mib * 1048576))" /dev/urandom >"$T/blob"

# up_bytes prints the bytes the relay has passed to the container.
up_bytes() { cut -d' ' -f1 "$T/link.stat"; }
sink_bytes() { "$runtime" exec "$name" cat /tmp/sink.count 2>/dev/null || echo 0; }

# The sender starts first so that the sink has accepted the connection, then the baseline is taken
# and the transfer starts. The sender is the only load for a moment before the baseline.
python3 "$T/sender.py" "$lport" "$forward_data" &
sender=$!
sleep 3
link0=$(up_bytes)
sink0=$(sink_bytes)
t0=$(date +%s%N)
call transfer_push local_path="$T/blob" remote_path=/tmp/bs-measure-blob parallel=4
t1=$(date +%s%N)
# Read the counters in the order of the baseline (link, then sink), so that the delay between the two reads
# mostly cancels out. Both update at most 0.5 s late, which is small against the transfer.
sleep 1
link1=$(up_bytes)
sink1=$(sink_bytes)
kill "$sender" 2>/dev/null || true
sender=
has_bytes=$((size_mib * 1048576))
grep -F "\"bytes\":$has_bytes" "$out" >/dev/null || fail "transfer_push: expected $has_bytes bytes"

link=$((link1 - link0))
fwd=$((sink1 - sink0))
secs=$(python3 -c 'import sys; print("%.1f" % ((int(sys.argv[2]) - int(sys.argv[1])) / 1e9))' "$t0" "$t1")
[ "$link" -gt 0 ] || fail "no bytes passed the relay"
pct=$(python3 -c 'import sys; print("%.1f" % (100.0 * int(sys.argv[1]) / int(sys.argv[2])))' "$fwd" "$link")
echo "share: rate=$rate link=$link fwdbytes=$fwd forward=$pct% seconds=$secs size_mib=$size_mib parallel=4 compress=${compress:-default} forward_data=$forward_data"
if [ -n "$compress" ]; then
	"$client" session status --session "$sess" | python3 -c 'import json, sys; c = json.load(sys.stdin)["compression"]; print("compression: " + " ".join("%s=%s" % (k, c[k]) for k in sorted(c)))'
fi
