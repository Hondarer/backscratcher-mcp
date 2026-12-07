#!/bin/bash
# Offline tests for apply_default_extensions (scripts/lib/common.sh), the default extension step
# of install.sh. A stub replaces the code-server command line, so no code-server or network is
# used. Requires bash, sha256sum and grep.
# Usage: bash tests/extensions.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
export HOME="$T/home"
mkdir -p "$HOME"
# shellcheck source=../scripts/lib/common.sh
. "$SKILL/scripts/lib/common.sh"
BSCS_PACKAGES_DIR="$T/packages"
BSCS_MARKER="$T/marker"
fails=0

# The stub keeps installed extension IDs in $T/installed; a .vsix file holds the ID it installs.
: >"$T/installed"
code_server_cli() {
  case "$1" in
    --list-extensions) cat "$T/installed" ;;
    --install-extension) cat "$2" >>"$T/installed" ;;
  esac
}

# kit LINE... writes the extension list of the kit; LINE is ID (an extension in the kit) or
# "# skipped ID: reason".
kit() {
  local dir="$BSCS_PACKAGES_DIR/extensions/linux-amd64" line
  rm -rf "$dir"
  mkdir -p "$dir"
  {
    echo "# Default extensions for linux-amd64"
    for line in "$@"; do
      case "$line" in
        \#*) echo "$line" ;;
        *)
          printf '%s\n' "$line" >"$dir/$line.vsix"
          echo "$line@1.0.0 universal $(sha256_of "$dir/$line.vsix") $line.vsix"
          ;;
      esac
    done
  } >"$dir/resolved-extensions.txt"
}

check() { # check DESCRIPTION CONDITION...
  local d=$1
  shift
  if "$@"; then echo "ok   $d"; else
    echo "FAIL $d"
    fails=$((fails + 1))
  fi
}
installed() { grep -Fqx "$1" "$T/installed"; }
recorded() { grep -Fqx "$1" "$BSCS_MARKER"; }

# A download that could not reach Open VSX skipped one extension.
kit pub.a "# skipped pub.b: query failed: <urlopen error timed out>"
apply_default_extensions linux-amd64 >"$T/out"
check "installs the extensions in the kit" installed pub.a
check "records them" recorded pub.a
check "does not record a skipped extension" eval '! recorded pub.b'
check "warns about skipped extensions" grep -q "skipped 1 default extension" "$T/out"

# A later kit that has the skipped extension installs it.
kit pub.a pub.b
apply_default_extensions linux-amd64 >"$T/out"
check "installs an extension skipped before" installed pub.b
check "records it" recorded pub.b

# An extension the user removed stays removed.
grep -vFx pub.a "$T/installed" >"$T/rest" || true
mv "$T/rest" "$T/installed"
apply_default_extensions linux-amd64 >"$T/out"
check "does not install a recorded extension again" eval '! installed pub.a'

# An empty marker (the format of earlier versions) records nothing.
: >"$BSCS_MARKER"
apply_default_extensions linux-amd64 >"$T/out"
check "takes an empty marker as no record" installed pub.a
check "records every extension then" eval 'recorded pub.a && recorded pub.b'

if [ "$fails" -ne 0 ]; then
  echo "$fails test(s) failed"
  exit 1
fi
echo "all tests passed"
