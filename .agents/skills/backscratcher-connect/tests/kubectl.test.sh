#!/bin/sh
# Place a Linux backscratcher (amd64 or arm64) into a Pod of a kind cluster with kubectl cp
# and call sys_get_info, exec_run and fs_read through session start --detach and kubectl exec -i.
# Follows docs/ja/container.md (kubectl cp to /tmp/backscratcher, -i and no -t) and
# docs/ja/cli-without-mcp.md (session start --detach, then call; the session runs the same
# bridge as "backscratcher bridge -- kubectl exec -i <pod> -- <path> --mcp --allow-write").
# The cluster, the kubeconfig and the session directory are removed on exit, also on failure.
# Usage: kubectl.test.sh /path/to/backscratcher-linux
set -eu

usage() {
	echo "usage: kubectl.test.sh BACKSCRATCHER_LINUX" >&2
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
for tool in kind kubectl docker; do
	if ! command -v "$tool" >/dev/null 2>&1; then
		echo "$tool is not on PATH" >&2
		exit 1
	fi
done

# debian:stable-slim is a glibc image with tar (kubectl cp needs tar in the container)
# and a shell (exec_run command needs one).
image=debian:stable-slim
cluster=bs-kc-$$
pod=bs-pod
sess=bskc
session_dir=$(mktemp -d /tmp/bs-sess.XXXXXX)
export BACKSCRATCHER_SESSION_DIR="$session_dir"
# A private kubeconfig: kind writes the cluster here and the user's ~/.kube/config is not touched.
export KUBECONFIG="$session_dir/kubeconfig"
out=$session_dir/out
err=$session_dir/err
created=

cleanup() {
	if [ -n "${client:-}" ] && [ -n "${sess:-}" ]; then
		"$client" session stop --session "$sess" >/dev/null 2>&1 || true
	fi
	if [ -n "${created:-}" ]; then
		kind delete cluster --name "$cluster" >/dev/null 2>&1 || true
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
	if [ -n "${created:-}" ] && [ -n "${client:-}" ] && [ -n "${sess:-}" ]; then
		echo "--- session log ---" >&2
		"$client" session logs --session "$sess" >&2 || true
	fi
	exit 1
}

echo "host: $arch"
echo "image: $image"
echo "kind version:"
kind version
echo "kubectl client version:"
kubectl version --client

# Create the cluster (created is set first so that a half-created cluster is deleted on exit).
created=1
if ! kind create cluster --name "$cluster" --wait 180s >"$out" 2>"$err"; then
	fail "kind create cluster failed; the cluster cannot be created on this host (design 2.7 stop condition)"
fi
cat "$out"
kubectl cluster-info
echo "kubernetes server version:"
kubectl version
kubectl get nodes -o wide

kubectl run "$pod" --image="$image" --restart=Never --command -- sleep infinity
if ! kubectl wait --for=condition=Ready "pod/$pod" --timeout=180s >"$out" 2>"$err"; then
	kubectl describe "pod/$pod" >&2 || true
	fail "pod $pod did not become Ready"
fi

if ! kubectl cp "$client" "$pod:/tmp/backscratcher" >"$out" 2>"$err"; then
	fail "kubectl cp"
fi
if ! kubectl exec "$pod" -- chmod +x /tmp/backscratcher >"$out" 2>"$err"; then
	fail "chmod in the pod"
fi
if ! kubectl exec "$pod" -- /tmp/backscratcher --version >"$out" 2>"$err"; then
	fail "pod backscratcher --version"
fi
if ! grep -F 'backscratcher ' "$out" >/dev/null; then
	fail "pod backscratcher --version text"
fi
echo "pod version:"
cat "$out"

"$client" session start --detach --session "$sess" -- \
	kubectl exec -i "$pod" -- /tmp/backscratcher --mcp --allow-write

if ! "$client" call sys_get_info --session "$sess" >"$out" 2>"$err"; then
	fail "sys_get_info"
fi
case $arch in
x86_64) want_arch=amd64 ;;
aarch64) want_arch=arm64 ;;
esac
if ! grep -F '"os":"linux"' "$out" >/dev/null; then
	fail "sys_get_info os"
fi
if ! grep -F "\"arch\":\"$want_arch\"" "$out" >/dev/null; then
	fail "sys_get_info arch (want $want_arch)"
fi
echo "ok sys_get_info"

if ! "$client" call exec_run --session "$sess" command='printf %s backscratcher-kubectl-ok' >"$out" 2>"$err"; then
	fail "exec_run"
fi
if ! grep -F '"exit_code":0' "$out" >/dev/null; then
	fail "exec_run exit_code"
fi
if ! grep -F 'backscratcher-kubectl-ok' "$out" >/dev/null; then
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
