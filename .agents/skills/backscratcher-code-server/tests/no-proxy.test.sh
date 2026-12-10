#!/bin/bash
# Offline tests for merge_no_proxy_value and apply_no_proxy (scripts/lib/common.sh), the NO_PROXY
# step of start.sh. Requires bash.
# Usage: bash tests/no-proxy.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
export HOME="$T/home"
mkdir -p "$HOME"
# shellcheck source=../scripts/lib/common.sh
. "$SKILL/scripts/lib/common.sh"
fails=0

expect() { # expect DESCRIPTION EXPECTED ACTUAL
  if [ "$2" = "$3" ]; then echo "ok   $1"; else
    echo "FAIL $1: expected '$2', got '$3'"
    fails=$((fails + 1))
  fi
}
# applied VAR=VALUE... prints "NO_PROXY|no_proxy" after apply_no_proxy in a clean environment.
applied() {
  (
    unset HTTPS_PROXY https_proxy HTTP_PROXY http_proxy NO_PROXY no_proxy
    for kv in "$@"; do export "${kv?}"; done
    apply_no_proxy
    echo "${NO_PROXY-unset}|${no_proxy-unset}"
  )
}

expect "no existing value" "127.0.0.1,localhost,::1" "$(merge_no_proxy_value "")"
expect "appends after existing values" "example.com,127.0.0.1,localhost,::1" "$(merge_no_proxy_value "example.com")"
expect "adds only missing values" "localhost,10.0.0.1,127.0.0.1,::1" "$(merge_no_proxy_value "localhost,10.0.0.1")"
expect "keeps duplicates and adds nothing when all present" "localhost,localhost, 127.0.0.1,::1,a" "$(merge_no_proxy_value "localhost,localhost, 127.0.0.1,::1,a")"
expect "does not match a longer name" "localhost.localdomain,127.0.0.1,localhost,::1" "$(merge_no_proxy_value "localhost.localdomain")"

expect "no proxy leaves both unset" "unset|unset" "$(applied)"
expect "no proxy leaves existing values" "a|b" "$(applied NO_PROXY=a no_proxy=b)"
expect "HTTPS_PROXY sets both" "127.0.0.1,localhost,::1|127.0.0.1,localhost,::1" "$(applied HTTPS_PROXY=http://127.0.0.1:1)"
expect "http_proxy merges each variable" "a,127.0.0.1,localhost,::1|localhost,127.0.0.1,::1" "$(applied http_proxy=http://127.0.0.1:1 NO_PROXY=a no_proxy=localhost)"
expect "https_proxy counts" "127.0.0.1,localhost,::1|127.0.0.1,localhost,::1" "$(applied https_proxy=http://127.0.0.1:1)"
expect "HTTP_PROXY counts" "127.0.0.1,localhost,::1|127.0.0.1,localhost,::1" "$(applied HTTP_PROXY=http://127.0.0.1:1)"

if [ "$fails" -ne 0 ]; then
  echo "$fails test(s) failed"
  exit 1
fi
echo "all tests passed"
