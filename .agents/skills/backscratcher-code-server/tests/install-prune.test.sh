#!/bin/bash
# Offline tests for install.sh --prune, the archive removal after install, and uninstall.sh --purge.
# A copy of the skill runs against a stub code-server (a shell script in a fake release archive),
# so no real code-server or network is used. Requires bash, tar, gzip, sha256sum and od.
# Usage: bash tests/install-prune.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
export HOME="$T/home"
unset XDG_RUNTIME_DIR XDG_DATA_HOME
mkdir -p "$HOME"
fails=0

check() { # check DESCRIPTION CONDITION...
  local d=$1
  shift
  if "$@"; then echo "ok   $d"; else
    echo "FAIL $d"
    fails=$((fails + 1))
  fi
}
exists() { [ -e "$1" ]; }
missing() { [ ! -e "$1" ] && [ ! -L "$1" ]; }

case "$(uname -m)" in
  x86_64) TYPE=linux-amd64 ;;
  aarch64 | arm64) TYPE=linux-arm64 ;;
  *) echo "unsupported architecture"; exit 0 ;;
esac

# The kit: the scripts of the skill with a version.env of the test version.
KIT="$T/kit"
mkdir -p "$KIT"
cp -R "$SKILL/scripts" "$SKILL/defaults" "$KIT/"
VER=9.9.9

# make_archive VERSION builds packages/code-server-VERSION-TYPE.tar.gz with a stub code-server.
make_archive() {
  local v=$1 d="$T/build/code-server-$1-$TYPE"
  rm -rf "$T/build"
  mkdir -p "$d/bin" "$d/lib" "$KIT/packages"
  cat >"$d/bin/code-server" <<'STUB'
#!/bin/sh
case " $* " in
  *" --version "*) echo "9.9.9 stub" ;;
esac
exit 0
STUB
  printf '#!/bin/sh\nexit 0\n' >"$d/lib/node"
  chmod +x "$d/bin/code-server" "$d/lib/node"
  tar -C "$T/build" -czf "$KIT/packages/code-server-$v-$TYPE.tar.gz" "code-server-$v-$TYPE"
}

make_archive "$VER"
sum=$(sha256sum "$KIT/packages/code-server-$VER-$TYPE.tar.gz" | cut -d' ' -f1)
cat >"$KIT/version.env" <<ENV
CODE_SERVER_VERSION=$VER
CODE_SERVER_VSCODE_VERSION=1.0.0
CODE_SERVER_PORT_FIRST=8000
CODE_SERVER_PORT_LAST=8079
CODE_SERVER_INSTALL_MIB=1
CODE_SERVER_LINUX_AMD64_SHA256=$sum
CODE_SERVER_LINUX_ARM64_SHA256=$sum
CODE_SERVER_WINDOWS_AMD64_SHA256=$sum
ENV
mkdir -p "$KIT/packages/extensions/$TYPE"
echo "# Default extensions for $TYPE" >"$KIT/packages/extensions/$TYPE/resolved-extensions.txt"

LIB="$HOME/.local/lib/backscratcher-code-server"
PK="$KIT/packages"
# Leftovers of older versions: installations, the remote-dns copy of the current version, archives.
mkdir -p "$LIB/code-server-1.0.0/bin" "$LIB/code-server-1.0.0-remote-dns-v1" "$LIB/code-server-$VER-remote-dns-v1"
: >"$PK/code-server-1.0.0-$TYPE.tar.gz"
: >"$PK/code-server-1.0.0-windows-amd64.tar.gz"

bash "$KIT/scripts/linux/install.sh" >"$T/out" 2>&1 || { cat "$T/out"; echo "FAIL install.sh"; exit 1; }
check "installs the current version" exists "$LIB/code-server-$VER/bin/code-server"
check "deletes the installed archive from packages/" missing "$PK/code-server-$VER-$TYPE.tar.gz"
check "keeps an older installation without --prune" exists "$LIB/code-server-1.0.0"
check "keeps an older archive without --prune" exists "$PK/code-server-1.0.0-$TYPE.tar.gz"
check "keeps the extension list" exists "$PK/extensions/$TYPE/resolved-extensions.txt"

# --prune: older installations and archives go; the current version and its remote-dns copy stay.
make_archive "$VER"
bash "$KIT/scripts/linux/install.sh" --prune >"$T/out" 2>&1 || { cat "$T/out"; echo "FAIL install.sh --prune"; exit 1; }
check "--prune deletes an older installation" missing "$LIB/code-server-1.0.0"
check "--prune deletes the remote-dns copy of an older version" missing "$LIB/code-server-1.0.0-remote-dns-v1"
# shellcheck disable=SC2016 # eval expands the variables
check "--prune deletes older archives" eval '[ ! -e "$PK/code-server-1.0.0-$TYPE.tar.gz" ] && [ ! -e "$PK/code-server-1.0.0-windows-amd64.tar.gz" ]'
check "--prune keeps the current installation" exists "$LIB/code-server-$VER/bin/code-server"
check "--prune keeps the current remote-dns copy" exists "$LIB/code-server-$VER-remote-dns-v1"
check "--prune deletes the current archive" missing "$PK/code-server-$VER-$TYPE.tar.gz"

# An invalid option fails.
# shellcheck disable=SC2016 # eval expands the variables
check "rejects an unknown option" eval '! bash "$KIT/scripts/linux/install.sh" --bogus >/dev/null 2>&1'

# uninstall.sh without --purge keeps data; with --purge removes data, config and the socket folder.
SOCK="/tmp/backscratcher-code-server-$(id -u)"
# --purge removes that folder, so the test must not run where a real one exists.
if [ -e "$SOCK" ] || [ -L "$SOCK" ]; then
  echo "skip uninstall tests: $SOCK exists"
  [ "$fails" -eq 0 ] || exit 1
  echo "all tests passed"
  exit 0
fi
mkdir -m 700 "$SOCK"
: >"$SOCK/ipc.sock"
export XDG_RUNTIME_DIR="$T/run"
mkdir -p "$XDG_RUNTIME_DIR"
: >"$XDG_RUNTIME_DIR/backscratcher-code-server-ipc.sock"
: >"$XDG_RUNTIME_DIR/other.sock"
mkdir -p "$HOME/.local/share/code-server/coder-logs"

bash "$KIT/scripts/linux/uninstall.sh" >"$T/out" 2>&1 || { cat "$T/out"; echo "FAIL uninstall.sh"; exit 1; }
check "uninstall removes the installations" missing "$LIB"
check "uninstall keeps the configuration" exists "$HOME/.config/backscratcher-code-server/config.yaml"
check "uninstall keeps the data folder" exists "$HOME/.local/share/backscratcher-code-server"
check "uninstall keeps the runtime socket" exists "$XDG_RUNTIME_DIR/backscratcher-code-server-ipc.sock"
check "uninstall keeps the socket folder" exists "$SOCK"

bash "$KIT/scripts/linux/uninstall.sh" --purge >"$T/out" 2>&1 || { cat "$T/out"; echo "FAIL uninstall.sh --purge"; exit 1; }
check "--purge removes the configuration" missing "$HOME/.config/backscratcher-code-server"
check "--purge removes the data folder and kit" missing "$HOME/.local/share/backscratcher-code-server"
check "--purge removes coder-logs" missing "$HOME/.local/share/code-server"
check "--purge removes the runtime socket" missing "$XDG_RUNTIME_DIR/backscratcher-code-server-ipc.sock"
check "--purge keeps other files in XDG_RUNTIME_DIR" exists "$XDG_RUNTIME_DIR/other.sock"
check "--purge removes the socket folder under /tmp" missing "$SOCK"

if [ "$fails" -ne 0 ]; then
  echo "$fails test(s) failed"
  exit 1
fi
echo "all tests passed"
