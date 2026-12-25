#!/bin/sh
# Shared settings and helpers for the backscratcher-vscode-remote-ssh target scripts; sourced, not run.
# The scripts use POSIX sh so that they run on minimal Linux targets.

# The settings below are used by the scripts that source this file, not by this file itself.
# A directive before the first command applies to the whole file.
# shellcheck disable=SC2034
true

# die, require_cmd, free_mib and proc_pids come from the shared helpers (a copy of scripts/skill-lib/posix.sh).
# shellcheck source=../lib/posix.sh
. "$(cd "$(dirname "$0")" && pwd)/../lib/posix.sh"

BSVR_NAME=backscratcher-vscode-remote-ssh
BSVR_DATA_DIR=$HOME/.local/share/$BSVR_NAME
BSVR_SSHD_DIR=$BSVR_DATA_DIR/sshd
BSVR_SSHD_CONFIG=$BSVR_SSHD_DIR/sshd_config
# The inner sshd listens on 127.0.0.1 only; the bridge rule --forward-local-allow-host must name this port.
BSVR_SSHD_PORT=${BSVR_SSHD_PORT:-2222}
BSVR_SSHD=${BSVR_SSHD:-/usr/sbin/sshd}

# Layout that Remote - SSH and the VS Code CLI use on the target.
BSVR_VSCODE_DIR=$HOME/.vscode-server
BSVR_SERVERS_DIR=$BSVR_VSCODE_DIR/cli/servers
BSVR_LRU=$BSVR_SERVERS_DIR/lru.json
# The real CLI binaries; $BSVR_VSCODE_DIR/code-<C> is a wrapper that execs them.
BSVR_CLI_DIR=$BSVR_VSCODE_DIR/backscratcher-cli
# Disk space (MiB) that place.sh needs for one version: the extracted server (641 MiB measured
# with 1.144.1 linux-x64) and CLI (34 MiB), with headroom.
BSVR_PLACE_MIB=${BSVR_PLACE_MIB:-768}

# VS Code creates its sockets and folders in the temporary directory of Node.js (TMPDIR or /tmp).
BSVR_TMP_DIR=${TMPDIR:-/tmp}

# Programs under this user's ~/.vscode-server and the terminal shells they start as
# "bash --init-file ~/.vscode-server/..."; skill_terminals finds the other terminal shells. Matching the
# start of the command line keeps a caller whose arguments merely mention the path out of the
# match, and naming $HOME keeps other VS Code installations of the same user (such as a
# Remote - WSL server with a different HOME) out of it.
hsvr_home_re=$(printf '%s' "$BSVR_VSCODE_DIR" | sed 's/[][\.*^$+?(){}|]/\\&/g')
BSVR_PROC_PATTERN="^($hsvr_home_re/|[^ ]*bash --init-file $hsvr_home_re/)"

# check_commit C: C must be a full VS Code commit (40 lowercase hex digits).
check_commit() {
  case $1 in
    *[!0-9a-f]* | '') die "invalid commit (expected 40 lowercase hex digits): $1" ;;
  esac
  [ ${#1} -eq 40 ] || die "invalid commit (expected 40 lowercase hex digits): $1"
}

vscode_running() {
  proc_pids "$BSVR_PROC_PATTERN" >/dev/null || [ -n "$(skill_terminals)" ]
}

# The inner sshd of this skill passes BACKSCRATCHER_VSCODE_SKILL=1 to its sessions (start.sh, SetEnv).
# The VS Code Server, its agent host and the terminals started from such a session inherit it and keep
# it after they detach from the session, so the variable tells this skill's processes apart from a
# VS Code Server that the user started with an ordinary Remote - SSH connection under the same HOME.
# The parent process cannot tell them apart: the server detaches from it to outlive the connection.
BSVR_MARK=BACKSCRATCHER_VSCODE_SKILL=1

# marked PID succeeds when the process has the mark in its environment.
marked() {
  tr '\000' '\n' <"/proc/$1/environ" 2>/dev/null | grep -qx "$BSVR_MARK"
}

# skill_terminals prints the PIDs of the terminal shells of this skill's VS Code Server, whatever the
# shell is: a process with the mark and TERM_PROGRAM=vscode, which VS Code sets in its terminals, that
# leads a session with a controlling terminal. Programs run in the terminal inherit both variables but
# do not lead its session, and a program that detached from the terminal has no controlling terminal.
# A shell in tmux or screen (TMUX or STY is set) is left alone: it is meant to outlive the terminal.
skill_terminals() {
  for d in /proc/[0-9]*; do
    p=${d#/proc/}
    [ -r "$d/environ" ] || continue
    # After the name in parentheses, stat has: state ppid pgrp session tty_nr ...
    # shellcheck disable=SC2046 # split the fields
    set -- $(sed 's/^.*) //' "$d/stat" 2>/dev/null)
    [ "${4:-}" = "$p" ] && [ "${5:-0}" != 0 ] || continue
    marked "$p" || continue
    vars=$(tr '\000' '\n' <"$d/environ" 2>/dev/null | grep -E '^(TERM_PROGRAM|TMUX|STY)=' || true)
    if [ "$vars" = TERM_PROGRAM=vscode ]; then echo "$p"; fi
  done
}

# skill_pids and other_pids print the PIDs of this user's VS Code processes (BSVR_PROC_PATTERN) that
# this skill started, with its terminal shells, and of the others. A process that ended meanwhile is in
# neither list.
skill_pids() {
  {
    for p in $(proc_pids "$BSVR_PROC_PATTERN"); do
      [ -r "/proc/$p/environ" ] || continue
      if marked "$p"; then echo "$p"; fi
    done
    skill_terminals
  } | sort -un
}
other_pids() {
  for p in $(proc_pids "$BSVR_PROC_PATTERN"); do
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
  for d in "$BSVR_SERVERS_DIR"/Stable-*; do
    [ -d "$d" ] || continue
    wrapped "${d##*/Stable-}" || echo "${d##*/}"
  done
}

# The inner sshd runs with StrictModes yes: it refuses the authorized_keys file when a directory from
# the one holding it up to HOME is writable by the group or others, or owned by another user, even when
# the group is the user's private group (umask 002 on RHEL-family systems makes new directories 775).
# private_data_dirs makes the directories that only this skill uses private.
private_data_dirs() {
  chmod 700 "$BSVR_DATA_DIR" "$BSVR_SSHD_DIR"
}

# shared_dir_problems prints the directories above BSVR_DATA_DIR, up to HOME, that StrictModes would
# refuse, one per line with the reason. Other software uses them too, so the caller only reports them.
shared_dir_problems() {
  d=$(dirname "$BSVR_DATA_DIR")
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
  grep -q '^VSCODE_CLI_INITIAL_AH_VERSION=' "$BSVR_VSCODE_DIR/code-$1" 2>/dev/null
}
