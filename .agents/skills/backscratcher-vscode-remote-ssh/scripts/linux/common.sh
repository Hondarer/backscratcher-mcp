#!/bin/sh
# Shared settings and helpers for the backscratcher-vscode-remote-ssh target scripts; sourced, not run.
# The scripts use POSIX sh so that they run on minimal Linux targets.

# The settings below are used by the scripts that source this file, not by this file itself.
# shellcheck disable=SC2034
HSVR_NAME=backscratcher-vscode-remote-ssh
HSVR_DATA_DIR=$HOME/.local/share/$HSVR_NAME
HSVR_SSHD_DIR=$HSVR_DATA_DIR/sshd
HSVR_SSHD_CONFIG=$HSVR_SSHD_DIR/sshd_config
# The inner sshd listens on 127.0.0.1 only; the bridge rule --forward-local-allow-host must name this port.
HSVR_SSHD_PORT=${HSVR_SSHD_PORT:-2222}
HSVR_SSHD=${HSVR_SSHD:-/usr/sbin/sshd}

# Layout that Remote - SSH and the VS Code CLI use on the target.
HSVR_VSCODE_DIR=$HOME/.vscode-server
HSVR_SERVERS_DIR=$HSVR_VSCODE_DIR/cli/servers
HSVR_LRU=$HSVR_SERVERS_DIR/lru.json
# The real CLI binaries; $HSVR_VSCODE_DIR/code-<C> is a wrapper that execs them.
HSVR_CLI_DIR=$HSVR_VSCODE_DIR/backscratcher-cli
# Disk space (MiB) that place.sh needs for one version: the extracted server (641 MiB measured
# with 1.144.1 linux-x64) and CLI (34 MiB), with headroom.
HSVR_PLACE_MIB=${HSVR_PLACE_MIB:-768}

# VS Code creates its sockets and folders in the temporary directory of Node.js (TMPDIR or /tmp).
HSVR_TMP_DIR=${TMPDIR:-/tmp}

# Programs under this user's ~/.vscode-server and the terminal shells they start. Matching the
# start of the command line keeps a caller whose arguments merely mention the path out of the
# match, and naming $HOME keeps other VS Code installations of the same user (such as a
# Remote - WSL server with a different HOME) out of it.
hsvr_home_re=$(printf '%s' "$HSVR_VSCODE_DIR" | sed 's/[][\.*^$+?(){}|]/\\&/g')
HSVR_PROC_PATTERN="^($hsvr_home_re/|[^ ]*bash --init-file $hsvr_home_re/)"

die() {
  echo "error: $*" >&2
  exit 1
}

require_cmd() {
  for c in "$@"; do
    command -v "$c" >/dev/null 2>&1 || die "command not found: $c"
  done
}

# check_commit C: C must be a full VS Code commit (40 lowercase hex digits).
check_commit() {
  case $1 in
    *[!0-9a-f]* | '') die "invalid commit (expected 40 lowercase hex digits): $1" ;;
  esac
  [ ${#1} -eq 40 ] || die "invalid commit (expected 40 lowercase hex digits): $1"
}

# free_mib DIR prints the free space of the file system holding DIR (or its nearest existing parent).
free_mib() {
  d=$1
  while [ ! -d "$d" ]; do d=$(dirname "$d"); done
  df -Pk "$d" | awk 'NR == 2 { print int($4 / 1024) }'
}

vscode_running() {
  pgrep -u "$(id -u)" -f "$HSVR_PROC_PATTERN" >/dev/null 2>&1
}

# The inner sshd of this skill passes BACKSCRATCHER_VSCODE_SKILL=1 to its sessions (start.sh, SetEnv).
# The VS Code Server, its agent host and the terminals started from such a session inherit it and keep
# it after they detach from the session, so the variable tells this skill's processes apart from a
# VS Code Server that the user started with an ordinary Remote - SSH connection under the same HOME.
# The parent process cannot tell them apart: the server detaches from it to outlive the connection.
HSVR_MARK=BACKSCRATCHER_VSCODE_SKILL=1

# marked PID succeeds when the process has the mark in its environment.
marked() {
  tr '\000' '\n' <"/proc/$1/environ" 2>/dev/null | grep -qx "$HSVR_MARK"
}

# skill_pids and other_pids print the PIDs of this user's VS Code processes (HSVR_PROC_PATTERN) that
# this skill started, and of the others. A process that ended meanwhile is in neither list.
skill_pids() {
  for p in $(pgrep -u "$(id -u)" -f "$HSVR_PROC_PATTERN" 2>/dev/null); do
    [ -r "/proc/$p/environ" ] || continue
    if marked "$p"; then echo "$p"; fi
  done
}
other_pids() {
  for p in $(pgrep -u "$(id -u)" -f "$HSVR_PROC_PATTERN" 2>/dev/null); do
    [ -r "/proc/$p/environ" ] || continue
    marked "$p" || echo "$p"
  done
}

# show_pids PID... prints the PIDs with their command lines, one per line, on standard error.
show_pids() {
  for p in "$@"; do
    echo "  $p $(tr '\000' ' ' <"/proc/$p/cmdline" 2>/dev/null | cut -c1-200)" >&2
  done
}

# unplaced_versions prints the server folders (Stable-<C>) that place.sh did not place: Remote - SSH
# or the agent host downloaded them, for an ordinary connection or for start.sh --commit.
unplaced_versions() {
  for d in "$HSVR_SERVERS_DIR"/Stable-*; do
    [ -d "$d" ] || continue
    wrapped "${d##*/Stable-}" || echo "${d##*/}"
  done
}

# The inner sshd runs with StrictModes yes: it refuses the authorized_keys file when a directory from
# the one holding it up to HOME is writable by the group or others, or owned by another user, even when
# the group is the user's private group (umask 002 on RHEL-family systems makes new directories 775).
# private_data_dirs makes the directories that only this skill uses private.
private_data_dirs() {
  chmod 700 "$HSVR_DATA_DIR" "$HSVR_SSHD_DIR"
}

# shared_dir_problems prints the directories above HSVR_DATA_DIR, up to HOME, that StrictModes would
# refuse, one per line with the reason. Other software uses them too, so the caller only reports them.
shared_dir_problems() {
  d=$(dirname "$HSVR_DATA_DIR")
  while :; do
    # shellcheck disable=SC2046 # split the ls -ldn line into its fields
    set -- $(ls -ldn "$d")
    if [ "$3" != "$(id -u)" ] && [ "$3" != 0 ]; then
      echo "$d (owned by uid $3)"
    else
      case $1 in
        ?????w* | ????????w*) echo "$d (writable by the group or others: $1)" ;;
      esac
    fi
    [ "$d" = "$HOME" ] || [ "$d" = / ] && break
    d=$(dirname "$d")
  done
}

# wrapped C succeeds when ~/.vscode-server/code-C is a wrapper written by place.sh.
wrapped() {
  grep -q '^VSCODE_CLI_INITIAL_AH_VERSION=' "$HSVR_VSCODE_DIR/code-$1" 2>/dev/null
}
