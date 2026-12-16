#!/bin/sh
# Check remote-dns on a musl (Alpine) Linux target, where the LD_PRELOAD adapter does not work:
# backscratcher runs as root in a container with no network and with --remote-dns,
# --remote-dns-listen 127.0.0.1:53 and --remote-dns-configure, behind a bridge (session start --detach
# over docker exec -i). A name that only the bridge side can resolve must resolve in programs that
# do not use the adapter (a CGO_ENABLED=0 Go program, Node.js dns.resolve4 and busybox nslookup),
# and /etc/resolv.conf must be restored when the session ends. See docs/en/remote-dns.md.
# Usage: remote-dns-musl.test.sh /path/to/backscratcher-linux
# The image is BACKSCRATCHER_TEST_MUSL_IMAGE (default node:24-alpine; Node.js is checked when the image
# has it). On CI (CI is set) a missing prerequisite fails the test; elsewhere it is skipped with a message.
set -eu

[ $# -eq 1 ] || { echo "usage: remote-dns-musl.test.sh BACKSCRATCHER_LINUX" >&2; exit 2; }
client=$1
[ -f "$client" ] && [ -x "$client" ] || { echo "not an executable file: $client" >&2; exit 1; }

# unavailable reports a missing prerequisite: a failure on CI, a skip elsewhere.
unavailable() {
	if [ -n "${CI:-}" ]; then
		echo "FAIL: $*" >&2
		exit 1
	fi
	echo "skip remote-dns-musl: $*"
	exit 0
}

arch=$(uname -m)
if [ "$(uname -s)" != Linux ] || { [ "$arch" != x86_64 ] && [ "$arch" != aarch64 ]; }; then
	unavailable "needs a Linux amd64 or arm64 host; got $(uname -s)/$arch"
fi
runtime=${BACKSCRATCHER_TEST_RUNTIME:-docker}
command -v "$runtime" >/dev/null 2>&1 || unavailable "$runtime is not on PATH"
command -v go >/dev/null 2>&1 || unavailable "go is not on PATH (builds the CGO_ENABLED=0 test program)"
image=${BACKSCRATCHER_TEST_MUSL_IMAGE:-node:24-alpine}
if ! "$runtime" pull -q "$image" >/dev/null 2>&1 && ! "$runtime" image inspect "$image" >/dev/null 2>&1; then
	fallback=docker.io/library/alpine:latest
	[ -z "${CI:-}" ] && [ -z "${BACKSCRATCHER_TEST_MUSL_IMAGE:-}" ] || unavailable "cannot pull $image"
	echo "note: $image is unavailable; using $fallback (Node.js is not checked)"
	image=$fallback
	"$runtime" image inspect "$image" >/dev/null 2>&1 || "$runtime" pull -q "$image" >/dev/null 2>&1 || unavailable "cannot pull $image"
fi

name=bs-musl-$$
sess=bsmusl
work=$(mktemp -d /tmp/bs-musl.XXXXXX)
export BACKSCRATCHER_SESSION_DIR="$work/session"
mkdir -p "$BACKSCRATCHER_SESSION_DIR"
chmod 700 "$work" "$BACKSCRATCHER_SESSION_DIR"
out=$work/out
err=$work/err
hosts_line=
hostname_only=bs-dns-only.example.test

cleanup() {
	"$client" session stop --session "$sess" >/dev/null 2>&1 || true
	"$runtime" rm -f "$name" >/dev/null 2>&1 || true
	if [ -n "$hosts_line" ]; then
		# Rewrite /etc/hosts in place: it may be a bind mount.
		grep -vF "$hosts_line" /etc/hosts >"$work/hosts.new" || true
		# The input redirect is read by this shell, which is what is wanted here.
		# shellcheck disable=SC2024
		if [ -w /etc/hosts ]; then cat "$work/hosts.new" >/etc/hosts; else sudo -n tee /etc/hosts <"$work/hosts.new" >/dev/null; fi
	fi
	rm -rf "$work"
}
trap cleanup EXIT

fail() {
	echo "FAIL: $*" >&2
	for f in "$err" "$out"; do [ -f "$f" ] && { echo "--- $f ---" >&2; cat "$f" >&2; }; done
	echo "--- session log ---" >&2
	"$client" session logs --session "$sess" >&2 || true
	exit 1
}

# A name that only this (bridge) side resolves: on CI (disposable runners with passwordless sudo)
# an /etc/hosts entry of this host, removed on exit; elsewhere the host's own name when its hosts
# entry resolves it, so the test never edits a developer's /etc/hosts.
want=192.0.2.55
hosts_line="$want $hostname_only"
if [ -n "${CI:-}" ] && [ -w /etc/hosts ]; then
	echo "$hosts_line" >>/etc/hosts
elif [ -n "${CI:-}" ] && sudo -n true >/dev/null 2>&1; then
	echo "$hosts_line" | sudo -n tee -a /etc/hosts >/dev/null
else
	hosts_line=
	hostname_only=$(uname -n)
	want=$(getent ahostsv4 "$hostname_only" | awk 'NR==1 {print $1}')
	[ -n "$want" ] || unavailable "cannot add a name to /etc/hosts and $hostname_only does not resolve here"
fi
echo "name: $hostname_only -> $want"

echo "image: $image ($arch)"
"$runtime" run -d --name "$name" --network none "$image" sleep infinity >/dev/null
"$runtime" cp "$client" "$name:/tmp/backscratcher"
# Some runtimes create no resolv.conf without a network; the target rewrites an existing file.
"$runtime" exec "$name" sh -c '[ -e /etc/resolv.conf ] || : >/etc/resolv.conf'
"$runtime" exec "$name" cat /etc/resolv.conf >"$work/resolv.before"
if "$runtime" exec "$name" sh -c 'ls /lib/ld-musl-*.so.1 >/dev/null 2>&1'; then echo "libc: musl"; else fail "the image is not musl based"; fi

# The test program is static, so it uses the Go resolver, which reads /etc/resolv.conf itself.
mkdir "$work/prog"
cat >"$work/prog/main.go" <<'GO'
package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"time"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", os.Args[1])
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	for _, ip := range ips {
		fmt.Println(ip)
	}
}
GO
printf 'module resolvecheck\n\ngo %s\n' "$(go env GOVERSION | sed 's/^go//')" >"$work/prog/go.mod"
(cd "$work/prog" && CGO_ENABLED=0 go build -buildvcs=false -o resolvecheck .) || fail "build the test program"
"$runtime" cp "$work/prog/resolvecheck" "$name:/tmp/resolvecheck"

have_node=0
"$runtime" exec "$name" sh -c 'command -v node >/dev/null 2>&1' && have_node=1
[ "$have_node" = 1 ] || echo "note: no Node.js in $image; dns.resolve4 is not checked"
node_check='require("dns").resolve4(process.argv[1], (e, a) => { if (e) { console.log("error:", e.code); process.exit(1); } console.log(a.join(" ")); });'

# Podman copies the host's /etc/hosts into the container; the name must come from the bridge only.
# shellcheck disable=SC2016
"$runtime" exec "$name" sh -c 'grep -vF "$1" /etc/hosts >/tmp/hosts.new; cat /tmp/hosts.new >/etc/hosts' sh "$hostname_only"
# Before the session nothing in the container can resolve the name.
if "$runtime" exec "$name" /tmp/resolvecheck "$hostname_only" >"$out" 2>"$err"; then
	fail "the name resolves in the container without remote-dns"
fi

"$client" session start --detach --session "$sess" --remote-dns -- \
	"$runtime" exec -i "$name" /tmp/backscratcher --mcp --remote-dns --remote-dns-listen 127.0.0.1:53 --remote-dns-configure >"$out" 2>"$err" ||
	fail "session start"

"$runtime" exec "$name" cat /etc/resolv.conf >"$work/resolv.during"
grep -qx 'nameserver 127.0.0.1' "$work/resolv.during" || fail "/etc/resolv.conf was not pointed at 127.0.0.1"
echo "ok   resolv.conf points at the bridge-backed DNS server"

"$client" call sys_get_info --session "$sess" >"$out" 2>"$err" || fail "sys_get_info"
grep -qF '"remote_dns_adapter_error"' "$out" || fail "sys_get_info has no remote_dns_adapter_error"
grep -qF '"remote_dns_configured"' "$out" || fail "sys_get_info has no remote_dns_configured"
echo "ok   sys_get_info reports the adapter error and the configured change"

"$client" call dns_status --session "$sess" >"$out" 2>"$err" || fail "dns_status"
grep -qF 'without the preload adapter' "$out" || fail "dns_status has no adapter notice"
echo "ok   dns_status reports the adapter notice"

"$runtime" exec "$name" /tmp/resolvecheck "$hostname_only" >"$out" 2>"$err" || fail "CGO_ENABLED=0 Go program did not resolve $hostname_only"
grep -qxF "$want" "$out" || fail "CGO_ENABLED=0 Go program resolved to the wrong address"
echo "ok   remote-dns: CGO_ENABLED=0 Go program resolved $hostname_only to $want on a musl target"

if [ "$have_node" = 1 ]; then
	"$runtime" exec "$name" node -e "$node_check" "$hostname_only" >"$out" 2>"$err" || fail "Node.js dns.resolve4 did not resolve $hostname_only"
	grep -qxF "$want" "$out" || fail "Node.js dns.resolve4 resolved to the wrong address"
	echo "ok   remote-dns: Node.js dns.resolve4 resolved $hostname_only to $want on a musl target"
fi

# nslookup asks for AAAA too and exits non-zero when that query fails (this host's own upstream
# DNS may be unreachable), so the answer is checked, not the exit status.
"$runtime" exec "$name" nslookup "$hostname_only" >"$out" 2>"$err" || true
grep -qF "$want" "$out" || fail "busybox nslookup resolved to the wrong address"
echo "ok   remote-dns: busybox nslookup resolved $hostname_only to $want on a musl target"

"$client" call dns_status --session "$sess" >"$out" 2>"$err" || fail "dns_status after lookups"
grep -qF "$hostname_only" "$out" || fail "dns_status does not show the lookups"
echo "ok   dns_status shows the relayed lookups"

"$client" session stop --session "$sess" >"$out" 2>"$err" || fail "session stop"
restored=0
for _ in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20; do
	"$runtime" exec "$name" cat /etc/resolv.conf >"$work/resolv.after"
	if cmp -s "$work/resolv.before" "$work/resolv.after"; then restored=1; break; fi
	sleep 0.5
done
[ "$restored" = 1 ] || fail "/etc/resolv.conf was not restored"
echo "ok   /etc/resolv.conf restored after the session ended"
if "$runtime" exec "$name" /tmp/resolvecheck "$hostname_only" >"$out" 2>"$err"; then
	fail "the name still resolves after the session ended"
fi
echo "ok   remote-dns on a musl target (Alpine, root, --remote-dns-configure)"
