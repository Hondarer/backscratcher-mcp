#!/bin/sh
# Fetch, on the client, the VS Code CLI and server for one client commit and check them against
# the SHA-256 published by the VS Code update service. Runs on Linux and macOS clients.
# Usage: fetch.sh COMMIT [x64|arm64] [OUT_DIR]
#   COMMIT is the second line of `code --version` on the machine running VS Code.
#   x64 / arm64 is the CPU of the target (default x64).
#   OUT_DIR defaults to the skill's packages/ folder.
# Result: OUT_DIR/<COMMIT>-<ARCH>/{cli.tar.gz,server.tar.gz,SHA256SUMS,COMMIT}; place.sh takes
# that folder. A folder that already verifies is kept as it is.
set -eu
usage() {
  echo "usage: $0 COMMIT [x64|arm64] [OUT_DIR]" >&2
  exit 2
}
C=${1:-}
A=${2:-x64}
OUT=${3:-$(cd "$(dirname "$0")/../.." && pwd)/packages}
case $C in *[!0-9a-f]* | '') usage ;; esac
[ ${#C} -eq 40 ] || usage
case $A in x64 | arm64) ;; *) usage ;; esac
# shellcheck source=../lib/posix.sh
. "$(cd "$(dirname "$0")" && pwd)/../lib/posix.sh"
require_cmd curl

# json_string KEY reads one JSON object from stdin and prints the string value of KEY.
# python3 or node parses it, so spaces, line breaks and key order do not matter. Without either,
# sed accepts a "key" : "value" pair (whitespace around the colon) anywhere in the text.
json_string() {
  _js_key=$1
  _js=$(cat) || _js=
  if command -v python3 >/dev/null 2>&1; then
    printf '%s' "$_js" | python3 -c 'import json, sys
try:
    v = json.load(sys.stdin).get(sys.argv[1])
except Exception:
    v = None
sys.stdout.write("" if v is None else str(v))' "$_js_key" 2>/dev/null || true
    return 0
  fi
  if command -v node >/dev/null 2>&1; then
    printf '%s' "$_js" | node -e 'var s="";process.stdin.on("data",function(d){s+=d});process.stdin.on("end",function(){var v;try{v=JSON.parse(s)[process.argv[1]]}catch(e){v=null}process.stdout.write(v==null?"":String(v))})' "$_js_key" 2>/dev/null || true
    return 0
  fi
  printf '%s' "$_js" | tr -d '\n\r' | sed -n 's/.*"'"$_js_key"'"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1 || true
}

# sha256_check DIR succeeds when the files in DIR match DIR/SHA256SUMS; the per-file lines are hidden.
sha256_check() {
  sha256_verify "$1" >/dev/null
}

D=$OUT/$C-$A
if [ -f "$D/COMMIT" ] && [ -f "$D/SHA256SUMS" ] && sha256_check "$D" 2>/dev/null; then
  echo "verified distribution already present: $D"
  exit 0
fi
API=https://update.code.visualstudio.com/api/versions/commit:$C
mkdir -p "$D"
rm -f "$D/COMMIT" "$D/SHA256SUMS"
: >"$D/SHA256SUMS.tmp"
# The CLI build for Alpine is statically linked and runs on glibc targets too; Remote - SSH uses it.
for pair in "cli-alpine-$A cli.tar.gz" "server-linux-$A server.tar.gz"; do
  set -- "${pair% *}" "${pair#* }"
  meta=$(curl -fsS --retry 3 --connect-timeout 20 "$API/$1/stable") ||
    { echo "error: the update service has no $1 build for $C" >&2; exit 1; }
  # The response is one JSON object. Spacing and key order vary, so parse it when a JSON tool exists.
  url=$(printf '%s' "$meta" | json_string url)
  sha=$(printf '%s' "$meta" | json_string sha256hash)
  ver=$(printf '%s' "$meta" | json_string productVersion)
  [ -n "$url" ] && [ -n "$sha" ] || { echo "error: no download information for $1 at $C" >&2; exit 1; }
  echo "downloading $1 $ver"
  curl -fL --retry 3 --retry-delay 2 --connect-timeout 20 -o "$D/$2.part" "$url"
  mv "$D/$2.part" "$D/$2"
  printf '%s  %s\n' "$sha" "$2" >>"$D/SHA256SUMS.tmp"
done
mv "$D/SHA256SUMS.tmp" "$D/SHA256SUMS"
sha256_check "$D" || die "SHA-256 mismatch in $D"
printf '%s\n' "$C" >"$D/COMMIT"
echo "saved $D ($(du -sh "$D" | cut -f1))"
