#!/bin/sh
# Shared POSIX sh helpers of the backscratcher skills; sourced, not run.
# DO NOT EDIT a copy of this file (.agents/skills/*/scripts/lib/posix.sh). The source of truth is
# scripts/skill-lib/posix.sh in the repository root; edit it there and copy it to every skill. The
# test in internal/skilllib fails when a copy differs.
# Only POSIX sh features and tools that BusyBox and macOS also have are used. Variables of the
# functions start with _ so that they stay out of the way of the sourcing script.

die() {
  echo "error: $*" >&2
  exit 1
}

# require_cmd CMD... stops unless every CMD is found.
require_cmd() {
  for _c in "$@"; do
    command -v "$_c" >/dev/null 2>&1 || die "command not found: $_c"
  done
}

# sh_quote ARG prints ARG single-quoted for safe evaluation by a POSIX shell.
sh_quote() {
  printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\\\\''/g")"
}

# plain_word ARG succeeds when ARG is not empty and has only letters, digits and _@%+=:,./- :
# cmd, PowerShell and POSIX shells read such a word as the same single word, without quoting.
plain_word() {
  case $1 in
    '' | *[!A-Za-z0-9_@%+=:,./-]*) return 1 ;;
  esac
}

# hop_quote TEXT prints TEXT for the command line of a jump host, as one argument of ssh there. Text
# made only of plain words (see plain_word) and spaces is printed as it is: ssh joins its arguments
# with spaces, so the next host receives the same words in the same order (repeated, leading and
# trailing spaces may be lost), and every shell of the jump host (cmd too) leaves the words unchanged.
# Other text, and text that is empty or only spaces, is single-quoted for a POSIX shell (sh_quote).
hop_quote() {
  case $1 in
    *[!\ ]*) ;;
    *)
      sh_quote "$1"
      return
      ;;
  esac
  case $1 in
    *[!A-Za-z0-9_@%+=:,./\ -]*) sh_quote "$1" ;;
    *) printf '%s' "$1" ;;
  esac
}

# sha256_of FILE prints the SHA-256 of FILE (sha256sum, or shasum on macOS).
sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
  else
    shasum -a 256 "$1" | cut -d' ' -f1
  fi
}

# sha256_verify DIR checks the files that DIR/SHA256SUMS lists. It prints one line per file, so
# callers that want silence redirect standard output ("--quiet" is not used: BusyBox rejects it).
sha256_verify() {
  if command -v sha256sum >/dev/null 2>&1; then
    (cd "$1" && sha256sum -c SHA256SUMS)
  else
    (cd "$1" && shasum -a 256 -c SHA256SUMS)
  fi
}

# free_kib DIR prints the free space in KiB of the file system that holds DIR (or its nearest
# existing parent). It prints nothing and fails when df gives no number.
free_kib() {
  _d=$1
  while [ ! -d "$_d" ]; do _d=$(dirname "$_d"); done
  _a=$(df -Pk "$_d" 2>/dev/null | tail -n 1 | tr -s ' ' | cut -d' ' -f4)
  case $_a in
    '' | *[!0-9]*) return 1 ;;
  esac
  echo "$_a"
}

# free_mib DIR is free_kib in MiB.
free_mib() {
  _k=$(free_kib "$1") || return 1
  echo $((_k / 1024))
}

# require_proc stops unless /proc lists processes (Linux), which proc_pids reads.
require_proc() {
  [ -r /proc/self/cmdline ] || die "/proc is not available: cannot look for running processes"
}

# proc_pids PATTERN prints the PIDs of this user's processes whose command line (arguments joined
# by single spaces) matches the extended regular expression PATTERN, like `pgrep -u UID -f`
# without needing procps. The calling shell is left out. It succeeds when it printed a PID.
proc_pids() {
  _found=1
  _me=$(id -u)
  for _p in /proc/[0-9]*; do
    _pid=${_p#/proc/}
    [ "$_pid" = "$$" ] && continue
    # The effective UID is the second field of the Uid: line (test -O is not POSIX).
    _uid=$(sed -n 's/^Uid:[[:space:]]*[0-9]*[[:space:]]*\([0-9]*\).*/\1/p' "$_p/status" 2>/dev/null) || continue
    [ "$_uid" = "$_me" ] || continue
    _cmd=$({ tr '\000' ' ' <"$_p/cmdline" | sed 's/ $//'; } 2>/dev/null) || continue
    [ -n "$_cmd" ] || continue
    if printf '%s\n' "$_cmd" | grep -Eq -- "$1"; then
      echo "$_pid"
      _found=0
    fi
  done
  return $_found
}
