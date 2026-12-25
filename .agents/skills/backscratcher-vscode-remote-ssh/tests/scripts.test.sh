#!/bin/sh
# Offline tests for the backscratcher-vscode-remote-ssh scripts. They run the target and client
# scripts against a temporary HOME and TMPDIR with fake VS Code archives and a fake sshd; no
# network, real sshd or VS Code is used. Requires sh, tar, gzip, sha256sum, pgrep, pkill, ps and ssh-keygen.
# cleanup.sh stops processes, so run the tests in a disposable container, for example:
#   podman run --rm -v "$PWD/.agents/skills/backscratcher-vscode-remote-ssh:/skill:ro" IMAGE \
#     sh /skill/tests/scripts.test.sh
# Usage: sh tests/scripts.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
export HOME="$T/home" TMPDIR="$T/tmp"
mkdir -p "$HOME" "$TMPDIR"
fails=0
pass() { echo "ok   $*"; }
fail() {
  echo "FAIL $*"
  fails=$((fails + 1))
}
# check and check_fails keep the output of the command in $T/out; $T/last holds the output of
# the previous check, so that a check can inspect it.
run() {
  [ -f "$T/out" ] && mv "$T/out" "$T/last"
  "$@" >"$T/out" 2>&1
}
check() { # check DESCRIPTION COMMAND...
  d=$1
  shift
  if run "$@"; then pass "$d"; else
    fail "$d"
    sed 's/^/     /' "$T/out"
  fi
}
check_fails() { # check_fails DESCRIPTION PATTERN COMMAND...
  d=$1
  p=$2
  shift 2
  if run "$@"; then
    fail "$d (succeeded)"
  elif grep -q -- "$p" "$T/out"; then pass "$d"; else
    fail "$d (no \"$p\")"
    sed 's/^/     /' "$T/out"
  fi
}

# make_dist COMMIT VERSION: a folder in the layout fetch.sh writes.
make_dist() {
  d=$T/dist/$1-x64
  mkdir -p "$d" "$T/build/$1/cli" "$T/build/$1/srv/vscode-server-linux-x64"
  printf '#!/bin/sh\necho "code %s (commit %s)"\n' "$2" "$1" >"$T/build/$1/cli/code"
  chmod 755 "$T/build/$1/cli/code"
  printf '{\n  "commit": "%s",\n  "quality": "stable"\n}\n' "$1" >"$T/build/$1/srv/vscode-server-linux-x64/product.json"
  printf '{\n  "version": "%s"\n}\n' "$2" >"$T/build/$1/srv/vscode-server-linux-x64/package.json"
  tar -C "$T/build/$1/cli" -czf "$d/cli.tar.gz" code
  tar -C "$T/build/$1/srv" -czf "$d/server.tar.gz" vscode-server-linux-x64
  (cd "$d" && sha256sum cli.tar.gz server.tar.gz >SHA256SUMS)
  echo "$1" >"$d/COMMIT"
}

# The target scripts run from a copy that holds only the two folders that SKILL.md sends to the target
# (step 3 of the placement: scripts/linux and scripts/lib), so a file that they need but SKILL.md does
# not send makes the tests fail.
KIT=$T/kit
mkdir -p "$KIT/scripts"
cp -R "$SKILL/scripts/linux" "$SKILL/scripts/lib" "$KIT/scripts/"
L=$KIT/scripts/linux
A=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
B=bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb
make_dist $A 1.0.0
make_dist $B 1.0.1
V=$HOME/.vscode-server

# place.sh
check "place first version" sh "$L/place.sh" "$T/dist/$A-x64"
check "wrapper pins its own commit" grep -q "^VSCODE_CLI_INITIAL_AH_VERSION=$A exec \"$V/backscratcher-cli/code-$A\"" "$V/code-$A"
check "wrapper runs the CLI" sh -c "'$V/code-$A' --version | grep -q 'commit $A'"
check "server extracted" test -f "$V/cli/servers/Stable-$A/server/product.json"
check "place second version" sh "$L/place.sh" "$T/dist/$B-x64"
check "lru.json lists the newest first" test "$(cat "$V/cli/servers/lru.json")" = "[\"Stable-$B\",\"Stable-$A\"]"
check "status reports both without warnings" sh -c "sh '$L/status.sh' | grep -c 'cli=wrapper' | grep -qx 2"

touch "$V/cli/servers/Stable-$A/server/marker"
check "placing again keeps the placed server" sh -c "sh '$L/place.sh' '$T/dist/$A-x64' | grep -q 'kept the placed server' && test -f '$V/cli/servers/Stable-$A/server/marker'"
check "placing again puts the version first" test "$(cat "$V/cli/servers/lru.json")" = "[\"Stable-$A\",\"Stable-$B\"]"
rm -f "$V/cli/servers/Stable-$A/server/product.json"
check "an incomplete server is placed again" sh -c "sh '$L/place.sh' '$T/dist/$A-x64' | grep -q '^placed Stable-$A' && ! test -f '$V/cli/servers/Stable-$A/server/marker'"
cp -r "$T/dist/$A-x64" "$T/bad"
printf 'x' >>"$T/bad/cli.tar.gz"
check_fails "place rejects a SHA-256 mismatch" "SHA-256 mismatch" sh "$L/place.sh" "$T/bad"
check_fails "place rejects a missing file" "missing" sh "$L/place.sh" "$T/nowhere"
make_dist dddddddddddddddddddddddddddddddddddddddd 1.0.2
check_fails "place checks free space" "not enough disk space" env BSVR_PLACE_MIB=999999999 sh "$L/place.sh" "$T/dist/dddddddddddddddddddddddddddddddddddddddd-x64"

# status.sh warnings: a version that place.sh did not place is a problem only when a process of this
# skill (with the mark) uses it; otherwise an ordinary Remote - SSH connection downloaded it.
mkdir -p "$V/cli/servers/Stable-cccccccccccccccccccccccccccccccccccccccc/server"
check "status lists a server without CLI that the skill does not use" sh -c "sh '$L/status.sh' | grep -q '^other: Stable-cccccccccccccccccccccccccccccccccccccccc .*cli=none'"
# A link to sleep keeps the path as the first word of the command line, as a real server has.
ln -s "$(command -v sleep)" "$V/cli/servers/Stable-cccccccccccccccccccccccccccccccccccccccc/server/node"
"$V/cli/servers/Stable-cccccccccccccccccccccccccccccccccccccccc/server/node" 60 >/dev/null 2>&1 &
sleep 1
check "status does not warn about a server that only an ordinary connection runs" sh "$L/status.sh"
BACKSCRATCHER_VSCODE_SKILL=1 "$V/cli/servers/Stable-cccccccccccccccccccccccccccccccccccccccc/server/node" 61 >/dev/null 2>&1 &
sleep 1
check_fails "status warns about a server without CLI that the skill runs" "has no CLI" sh "$L/status.sh"
check "status warns that the skill runs an unpinned server" grep -q "running server Stable-cccccccccccccccccccccccccccccccccccccccc is not a pinned client commit" "$T/last"
pkill -f "^$V/cli/servers/Stable-cccccccccccccccccccccccccccccccccccccccc/server/node" || true
sleep 1
rm -rf "$V/cli/servers/Stable-cccccccccccccccccccccccccccccccccccccccc"
printf '#!/bin/sh\n' >"$V/code-$A.real"
cp "$V/code-$A" "$T/wrapper-a"
cp "$V/code-$A.real" "$V/code-$A"
chmod 755 "$V/code-$A"
check "status does not warn about an unwrapped CLI that the skill does not use" sh "$L/status.sh"
ln -s "$(command -v sleep)" "$V/cli/servers/Stable-$A/server/node"
BACKSCRATCHER_VSCODE_SKILL=1 "$V/cli/servers/Stable-$A/server/node" 62 >/dev/null 2>&1 &
sleep 1
check_fails "status warns about an unwrapped CLI that the skill uses" "not a place.sh wrapper" sh "$L/status.sh"
pkill -f "^$V/cli/servers/Stable-$A/server/node" || true
sleep 1
rm -f "$V/cli/servers/Stable-$A/server/node"
cp "$T/wrapper-a" "$V/code-$A"
rm -f "$V/code-$A.real"
check "status is clean again" sh "$L/status.sh"

# place.sh --prune
check_fails "prune rejects an unplaced commit" "not placed" sh "$L/place.sh" --prune cccccccccccccccccccccccccccccccccccccccc
check_fails "prune rejects a short commit" "invalid commit" sh "$L/place.sh" --prune abc
# A version that an ordinary Remote - SSH connection downloaded (no wrapper) is not pruned.
U=cccccccccccccccccccccccccccccccccccccccc
mkdir -p "$V/cli/servers/Stable-$U/server"
printf '#!/bin/sh\n' >"$V/code-$U"
chmod 755 "$V/code-$U"
# A process that runs from a version to prune stops the prune. (A link to sleep keeps the path as the
# first word of the command line, as a real server has.)
ln -s "$(command -v sleep)" "$V/cli/servers/Stable-$A/server/node"
"$V/cli/servers/Stable-$A/server/node" 60 >/dev/null 2>&1 &
sleep 1
check_fails "prune refuses while a version to remove is in use" "in use by running processes" sh "$L/place.sh" --prune $B
check "a refused prune removes nothing" test -d "$V/cli/servers/Stable-$A"
kill $! 2>/dev/null || true
sleep 1
rm -f "$V/cli/servers/Stable-$A/server/node"
check "prune keeps only the given commit" sh "$L/place.sh" --prune $B
check "prune reports the version it keeps" grep -qx "kept Stable-$U: not placed by place.sh" "$T/last"
check "pruned version is gone" sh -c "! test -e '$V/cli/servers/Stable-$A' && ! test -e '$V/code-$A' && ! test -e '$V/backscratcher-cli/code-$A'"
check "a version not placed by place.sh stays" sh -c "test -d '$V/cli/servers/Stable-$U/server' && test -f '$V/code-$U'"
check "lru.json lists the kept version only" test "$(cat "$V/cli/servers/lru.json")" = "[\"Stable-$B\"]"
rm -rf "$V/cli/servers/Stable-$U" "$V/code-$U"

# authorize.sh
ssh-keygen -q -t ed25519 -N '' -C test -f "$T/client_key"
ssh-keygen -q -t ed25519 -N '' -C second -f "$T/second_key"
S=$HOME/.local/share/backscratcher-vscode-remote-ssh/sshd
check_fails "authorize needs a command" "usage" sh "$L/authorize.sh"
check_fails "authorize rejects an unknown command" "usage" sh "$L/authorize.sh" "$(cat "$T/client_key.pub")"
check_fails "start needs a registered key" "register a client public key first" env BSVR_SSHD=/bin/true sh "$L/start.sh"
check_fails "authorize rejects a private key" "not an OpenSSH public key" sh "$L/authorize.sh" add "$(head -n 1 "$T/client_key")"
check_fails "authorize rejects a broken key" "rejected" sh "$L/authorize.sh" add "ssh-ed25519 AAAAbroken test"
check "authorize adds the key" sh "$L/authorize.sh" add "$(cat "$T/client_key.pub")"
check "authorize prints the host key" grep -q '^host key: ssh-ed25519 ' "$T/last"
hostkey=$(sed -n 's/^host key: //p' "$T/last")
[ -n "$hostkey" ] || fail "host key captured"
check "authorized_keys and host key are private" sh -c "test \$(stat -c %a '$S/authorized_keys') = 600 && test \$(stat -c %a '$S') = 700"
check "authorize adds a second machine's key" sh "$L/authorize.sh" add "$(cat "$T/second_key.pub")"
check "both keys are registered" sh -c "grep -c . '$S/authorized_keys' | grep -qx 2 && grep -q 'registered keys: 2' '$T/last'"
check "adding a key again keeps one copy" sh "$L/authorize.sh" add "$(cut -d' ' -f1,2 "$T/client_key.pub") renamed"
check "the key is still registered once" sh -c "grep -c . '$S/authorized_keys' | grep -qx 2"
check "authorize lists the keys and the host key" sh -c "sh '$L/authorize.sh' list | grep -c 'ED25519' | grep -qx 2 && sh '$L/authorize.sh' list | grep -qF '$hostkey'"
check "authorize removes one key" sh "$L/authorize.sh" remove "$(cat "$T/second_key.pub")"
check "the other key stays" sh -c "grep -c . '$S/authorized_keys' | grep -qx 1 && grep -qF \"\$(cut -d' ' -f2 '$T/client_key.pub')\" '$S/authorized_keys'"
check_fails "removing an unregistered key fails" "not registered" sh "$L/authorize.sh" remove "$(cat "$T/second_key.pub")"

# start.sh with a fake sshd that records how it was called
cat >"$T/sshd" <<'EOF'
#!/bin/sh
echo "fake-sshd $*" >>"$HOME/sshd.calls"
EOF
chmod 755 "$T/sshd"
check "start without proxy" env -u HTTPS_PROXY BSVR_SSHD="$T/sshd" sh "$L/start.sh"
check "start runs sshd in the foreground" grep -q "^fake-sshd -D -e -f $S/sshd_config\$" "$HOME/sshd.calls"
check "start validates the config first" grep -q "^fake-sshd -t -f $S/sshd_config.tmp\$" "$HOME/sshd.calls"
check "config listens on loopback port 2222" sh -c "grep -qx 'Port 2222' '$S/sshd_config' && grep -qx 'ListenAddress 127.0.0.1' '$S/sshd_config'"
check "config allows public keys only" sh -c "grep -qx 'PasswordAuthentication no' '$S/sshd_config' && grep -qx 'KbdInteractiveAuthentication no' '$S/sshd_config' && ! grep -q '^UsePAM' '$S/sshd_config'"
check "config passes only the mark of the skill" sh -c "grep -qx 'SetEnv BACKSCRATCHER_VSCODE_SKILL=1' '$S/sshd_config' && ! grep -q '^Subsystem' '$S/sshd_config'"
check "start with proxy and port" env HTTPS_PROXY=http://u:p@127.0.0.1:40000 BSVR_SSHD_PORT=2300 BSVR_SSHD="$T/sshd" sh "$L/start.sh"
check "config passes the proxy" grep -q '^SetEnv BACKSCRATCHER_VSCODE_SKILL=1 HTTPS_PROXY=http://u:p@127.0.0.1:40000 .*NO_PROXY=127.0.0.1,localhost,::1' "$S/sshd_config"
check "config uses the given port" grep -qx 'Port 2300' "$S/sshd_config"
check "start does not print the proxy URL" sh -c "! grep -q 'u:p@' '$T/last'"
check "start with --commit" env -u HTTPS_PROXY BSVR_SSHD="$T/sshd" sh "$L/start.sh" --commit $B
check "config pins the agent host" grep -q "^SetEnv BACKSCRATCHER_VSCODE_SKILL=1 VSCODE_CLI_INITIAL_AH_VERSION=$B\$" "$S/sshd_config"
check "status reports the pin" sh -c "sh '$L/status.sh' | grep -qx 'pin in sshd config: $B'"
check_fails "start rejects a bad commit" "invalid commit" env BSVR_SSHD="$T/sshd" sh "$L/start.sh" --commit xyz
check_fails "start needs sshd" "sshd not found" env BSVR_SSHD="$T/missing" sh "$L/start.sh"
chmod 775 "$HOME/.local/share/backscratcher-vscode-remote-ssh" "$S"
check "start makes the directories of the skill private" sh -c "env -u HTTPS_PROXY BSVR_SSHD='$T/sshd' sh '$L/start.sh' && test \$(stat -c %a '$HOME/.local/share/backscratcher-vscode-remote-ssh') = 700 && test \$(stat -c %a '$S') = 700"
chmod 775 "$HOME/.local"
rm -f "$HOME/sshd.calls"
check_fails "start refuses a group-writable directory on the way to the keys" "$HOME/.local (writable by the group or others" env -u HTTPS_PROXY BSVR_SSHD="$T/sshd" sh "$L/start.sh"
check "start leaves the shared directory as it is and runs no sshd" sh -c "test \$(stat -c %a '$HOME/.local') = 775 && ! test -e '$HOME/sshd.calls'"
chmod 755 "$HOME/.local"

# Fake VS Code Servers: one that this skill started (with the mark that its sshd passes), one that an
# ordinary Remote - SSH connection started under this HOME (no mark), and one under another HOME.
mkdir -p "$V/fake" "$T/other/.vscode-server/fake"
for d in "$V/fake" "$T/other/.vscode-server/fake"; do
  # A link to sleep keeps the path as the first word of the command line, as a real server has.
  ln -s "$(command -v sleep)" "$d/server"
done
BACKSCRATCHER_VSCODE_SKILL=1 "$V/fake/server" 61 >/dev/null 2>&1 &
"$V/fake/server" 62 >/dev/null 2>&1 &
BACKSCRATCHER_VSCODE_SKILL=1 "$T/other/.vscode-server/fake/server" 63 >/dev/null 2>&1 &
# Fake shells named zsh, each leading a session on its own terminal (script makes one): a terminal shell
# of this skill's server, and three to leave alone: a login shell of the skill's sshd (no TERM_PROGRAM),
# a shell in tmux, and a terminal of an ordinary connection (no mark).
ln -s "$(command -v sleep)" "$T/zsh"
in_pty() { script -qc "exec env $*" /dev/null >/dev/null 2>&1 </dev/null & }
in_pty BACKSCRATCHER_VSCODE_SKILL=1 TERM_PROGRAM=vscode "$T/zsh" 64
in_pty BACKSCRATCHER_VSCODE_SKILL=1 "$T/zsh" 65
in_pty BACKSCRATCHER_VSCODE_SKILL=1 TERM_PROGRAM=vscode TMUX=/tmp/tmux-0/default,1,0 "$T/zsh" 66
in_pty TERM_PROGRAM=vscode "$T/zsh" 67
sleep 1
check "the fake shells run" sh -c "for i in 64 65 66 67; do pgrep -f '^$T/zsh '\$i || exit 1; done"
check "status counts the server and the terminal shell of this skill" sh -c "sh '$L/status.sh' | grep -qx 'VS Code processes of this skill: 2'"
check "status counts the server started outside the skill" sh -c "sh '$L/status.sh' | grep -qx 'VS Code processes started outside this skill: 1'"
rm -f "$HOME/sshd.calls"
check_fails "start refuses while a server started outside the skill runs" "started outside this skill is running" env -u HTTPS_PROXY BSVR_SSHD="$T/sshd" sh "$L/start.sh"
check "start names the process" grep -q "$V/fake/server 62" "$T/last"
check "a refused start runs no sshd and stops nothing" sh -c "! test -e '$HOME/sshd.calls' && pgrep -f '^$V/fake/server 61' && pgrep -f '^$V/fake/server 62'"
mkdir -p "$TMPDIR/vscode-ipc-test"
check_fails "purge refuses while a server started outside the skill runs" "nothing purged" sh "$L/cleanup.sh" --purge
check "a refused purge removes and stops nothing" sh -c "test -d '$V' && test -d '$S' && pgrep -f '^$V/fake/server 61'"
check "cleanup runs" sh "$L/cleanup.sh"
check "cleanup stops the server of this skill and reports the one it leaves" sh -c "grep -qx 'VS Code Server processes of this skill left: 0' '$T/last' && grep -qx 'VS Code Server processes started outside this skill (left running): 1' '$T/last'"
check "cleanup leaves the server started outside the skill" pgrep -f "^$V/fake/server 62"
check "cleanup stops a terminal shell other than bash" sh -c "! pgrep -f '^$T/zsh 64'"
check "cleanup leaves login shells, tmux and other terminals" sh -c "for i in 65 66 67; do pgrep -f '^$T/zsh '\$i || exit 1; done"
pkill -f "^$T/zsh " || true
check "cleanup leaves another HOME alone" pgrep -f "^$T/other/\.vscode-server/fake/server"
check "cleanup keeps TMPDIR entries while a server runs" test -d "$TMPDIR/vscode-ipc-test"
pkill -f "^$V/fake/server 62" || true
pkill -f "^$T/other/\.vscode-server/fake/server" || true
sleep 1
rm -rf "$V/fake" "$T/other"
mkdir -p "$TMPDIR/code-test"
check "cleanup removes VS Code entries in TMPDIR" sh -c "sh '$L/cleanup.sh' | grep -qx 'removed $TMPDIR entries: 2'"
mkdir -p "$V/cli/servers/Stable-cccccccccccccccccccccccccccccccccccccccc/server"
check_fails "purge refuses with a version not placed by place.sh" "Stable-cccccccccccccccccccccccccccccccccccccccc is not placed by place.sh" sh "$L/cleanup.sh" --purge
check "a refused purge keeps the files" sh -c "test -d '$V' && test -d '$S'"
rm -rf "$V/cli/servers/Stable-cccccccccccccccccccccccccccccccccccccccc"
check "cleanup without purge keeps files" sh -c "sh '$L/cleanup.sh' && test -d '$V' && test -d '$S'"
mkdir -p "$HOME/.copilot"
check "cleanup --purge removes the server and skill data" sh -c "sh '$L/cleanup.sh' --purge && ! test -e '$V' && ! test -e '$HOME/.local/share/backscratcher-vscode-remote-ssh'"
check "cleanup --purge keeps ~/.copilot" test -d "$HOME/.copilot"

# client ssh-key.sh
C=$SKILL/scripts/client
check "ssh-key creates a key" sh "$C/ssh-key.sh" key t1
check "ssh-key prints the public key" grep -q '^ssh-ed25519 .* backscratcher-vscode-t1$' "$T/last"
pub1=$(grep '^ssh-ed25519' "$T/last" || true)
[ -n "$pub1" ] || fail "public key captured"
check "ssh-key keeps an existing key" sh -c "sh '$C/ssh-key.sh' key t1 | grep -qF '$pub1'"
check "ssh-key trust writes known_hosts" sh "$C/ssh-key.sh" trust t1 42222 dev "host key: $hostkey"
check "ssh-key prints the Host block" sh -c "grep -qx 'Host backscratcher-vscode-t1' '$T/last' && grep -qx '    Port 42222' '$T/last' && grep -qx '    StrictHostKeyChecking yes' '$T/last'"
check "known_hosts names the forwarded port" grep -q "^\[127.0.0.1\]:42222 ssh-ed25519 [A-Za-z0-9+/=]*\$" "$HOME/.ssh/backscratcher-vscode-t1_known_hosts"
check_fails "ssh-key rejects a bad name" "usage" sh "$C/ssh-key.sh" key "a b"
check_fails "ssh-key rejects a non-ed25519 host key" "HOST_KEY" sh "$C/ssh-key.sh" trust t1 42222 dev "ssh-rsa AAAA"

# fetch.sh argument checks (no network)
check_fails "fetch rejects a short commit" "usage" sh "$C/fetch.sh" abc
check_fails "fetch rejects an unknown arch" "usage" sh "$C/fetch.sh" $A riscv64
mkdir -p "$T/fetched"
cp -r "$T/dist/$A-x64" "$T/fetched/"
check "fetch keeps a verified folder" sh -c "sh '$C/fetch.sh' $A x64 '$T/fetched' | grep -q 'already present'"

# The scripts stay ASCII-only.
check "scripts are ASCII-only" sh -c "! LC_ALL=C grep -n '[^[:print:][:space:]]' '$SKILL'/scripts/*/*"

echo "failures: $fails"
[ "$fails" -eq 0 ]
