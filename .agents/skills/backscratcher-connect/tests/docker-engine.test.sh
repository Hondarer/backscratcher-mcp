#!/bin/sh
# Place a Linux backscratcher (amd64 or arm64) into a container with docker cp and call
# exec_run and fs_read through session start --detach and docker exec -i.
# Follows docs/ja/container.md (docker cp to /tmp/backscratcher, -i and no -t)
# and docs/ja/cli-without-mcp.md (session start --detach, then call).
# The same binary is the client, so the host must be Linux amd64 or arm64
# (the container image runs the host architecture).
# Usage: docker-engine.test.sh /path/to/backscratcher-linux
set -eu

usage() {
	echo "usage: docker-engine.test.sh BACKSCRATCHER_LINUX" >&2
	exit 2
}

[ $# -eq 1 ] || usage
client=$1
if [ ! -f "$client" ] || [ ! -x "$client" ]; then
	echo "not an executable file: $client" >&2
	exit 1
fi
arch=$(uname -m)
if [ "$(uname -s)" != Linux ] || { [ "$arch" != x86_64 ] && [ "$arch" != aarch64 ]; }; then
	echo "the Linux amd64 or arm64 binary must run on the host; got $(uname -s)/$(uname -m)" >&2
	exit 1
fi
if ! command -v docker >/dev/null 2>&1; then
	echo "docker is not on PATH" >&2
	exit 1
fi

# debian:stable-slim is a glibc image named in docs/ja/container.md and has a shell,
# so exec_run can use command (a shell-less image cannot).
image=debian:stable-slim
name=bs-de-$$
sess=bsde
session_dir=$(mktemp -d /tmp/bs-sess.XXXXXX)
export BACKSCRATCHER_SESSION_DIR="$session_dir"
out=$session_dir/out
err=$session_dir/err

cleanup() {
	if [ -n "${client:-}" ] && [ -n "${sess:-}" ]; then
		"$client" session stop --session "$sess" >/dev/null 2>&1 || true
	fi
	if [ -n "${name:-}" ]; then
		docker rm -f "$name" >/dev/null 2>&1 || true
	fi
	if [ -n "${session_dir:-}" ]; then
		rm -rf "$session_dir"
	fi
}
trap cleanup EXIT

fail() {
	echo "FAIL: $*" >&2
	if [ -f "${err:-}" ]; then
		echo "--- stderr ---" >&2
		cat "$err" >&2
	fi
	if [ -f "${out:-}" ]; then
		echo "--- stdout ---" >&2
		cat "$out" >&2
	fi
	if [ -n "${client:-}" ] && [ -n "${sess:-}" ]; then
		echo "--- session log ---" >&2
		"$client" session logs --session "$sess" >&2 || true
	fi
	exit 1
}

echo "host: $arch"
echo "image: $image"
docker run -d --name "$name" --network none "$image" sleep infinity
docker cp "$client" "$name:/tmp/backscratcher"
if ! docker exec "$name" /tmp/backscratcher --version >"$out" 2>"$err"; then
	fail "container backscratcher --version"
fi
if ! grep -F 'backscratcher ' "$out" >/dev/null; then
	fail "container backscratcher --version text"
fi
echo "container version:"
cat "$out"

"$client" session start --detach --session "$sess" -- \
	docker exec -i "$name" /tmp/backscratcher --mcp --allow-write

if ! "$client" call exec_run --session "$sess" command='printf %s backscratcher-docker-ok' >"$out" 2>"$err"; then
	fail "exec_run"
fi
if ! grep -F '"exit_code":0' "$out" >/dev/null; then
	fail "exec_run exit_code"
fi
if ! grep -F 'backscratcher-docker-ok' "$out" >/dev/null; then
	fail "exec_run stdout"
fi
echo "ok exec_run"

if ! "$client" call fs_read --session "$sess" path=/etc/os-release >"$out" 2>"$err"; then
	fail "fs_read"
fi
if ! grep -F '"path":"/etc/os-release"' "$out" >/dev/null; then
	fail "fs_read path"
fi
if ! grep -F 'PRETTY_NAME' "$out" >/dev/null; then
	fail "fs_read content"
fi
echo "ok fs_read"
