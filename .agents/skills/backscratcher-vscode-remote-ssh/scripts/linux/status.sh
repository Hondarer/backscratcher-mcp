#!/bin/sh
# Show the placed VS Code versions and the running VS Code processes, and warn about servers that
# place.sh did not place (the agent host or Remote - SSH downloaded them) or that run unpinned, when
# processes of this skill use them. Versions of an ordinary Remote - SSH connection are listed as other.
# Usage: status.sh   (exit status 1 when a warning was printed)
# Missing files and searches that match nothing are normal. "|| true" keeps set -e from stopping
# before those checks. A warning still exits 1.
set -eu
# shellcheck source=common.sh
. "$(cd "$(dirname "$0")" && pwd)/common.sh"
# The process checks below read /proc, and the agent host check uses ps. Without them every check
# would find no process and report that VS Code is not running, so fail first.
require_proc
require_cmd ps

warn=0
w() {
  echo "WARNING: $*" >&2
  warn=1
}
me=$(id -u)
pin=$(grep -o 'VSCODE_CLI_INITIAL_AH_VERSION=[0-9a-f]*' "$BSVR_SSHD_CONFIG" 2>/dev/null | sed 's/.*=//' || true)
echo "pin in sshd config: ${pin:-none}"
echo "lru.json: $(cat "$BSVR_LRU" 2>/dev/null || echo missing)"

# Only processes with the mark of this skill (see common.sh) are checked. A server of an ordinary
# Remote - SSH connection under the same HOME downloads its own versions, which are not a problem.
# skill_cmds prints "PID COMMAND LINE" for each of them.
skill_cmds() {
  for p in $(skill_pids); do
    echo "$p $(tr '\000' ' ' <"/proc/$p/cmdline" 2>/dev/null)"
  done
}
cmds=$(skill_cmds)
# Commits whose server or CLI the processes of this skill run.
used=$(printf '%s\n' "$cmds" |
  sed -n -e 's/.*\/Stable-\([0-9a-f]\{40\}\).*/\1/p' -e 's/.*\/code-\([0-9a-f]\{40\}\).*/\1/p' | sort -u | tr '\n' ' ')

for d in "$BSVR_SERVERS_DIR"/Stable-*; do
  [ -d "$d" ] || continue
  c=${d##*/Stable-}
  v=$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$d/server/package.json" 2>/dev/null | head -n 1 || true)
  if wrapped "$c"; then
    echo "placed: Stable-$c version=${v:-?} cli=wrapper size=$(du -sh "$d" | cut -f1)"
    continue
  fi
  if [ -x "$BSVR_VSCODE_DIR/code-$c" ]; then cli=unwrapped; else cli=none; fi
  case " $used " in
    *" $c "*) ;;
    *)
      echo "other: Stable-$c version=${v:-?} cli=$cli (not placed by place.sh; not used by this skill)"
      continue
      ;;
  esac
  echo "unplaced: Stable-$c version=${v:-?} cli=$cli size=$(du -sh "$d" | cut -f1) (used by this skill, not placed by place.sh)"
  case $cli in
    none) w "Stable-$c has no CLI: the agent host probably downloaded it" ;;
    unwrapped) [ "$c" = "$pin" ] || w "code-$c is not a place.sh wrapper: its agent host is not pinned" ;;
  esac
done

# The agent host supervisor runs its server in its own process group; that server must be the
# supervisor's own commit.
sup=$(printf '%s\n' "$cmds" | grep -E "^[0-9]+ $hsvr_home_re/[^ ]*code-[0-9a-f]* .*agent host" |
  sed -n 's/^\([0-9]*\) .*code-\([0-9a-f]\{40\}\) .*agent host.*/\1:\2/p' || true)
for s in $sup; do
  pid=${s%%:*}
  c=${s#*:}
  g=$(ps -o pgid= -p "$pid" | tr -d ' ' || true)
  ah=$(ps -o pgid= -o args= -u "$me" | awk -v g="$g" '$1 == g' |
    sed -n 's/.*\/Stable-\([0-9a-f]\{40\}\)\/server\/node .*/\1/p' | sort -u | tr '\n' ' ' || true)
  echo "agent host supervisor: code-$c (pid $pid) runs: ${ah:-no server}"
  for a in $ah; do
    [ "$a" = "$c" ] || w "agent host of code-$c runs Stable-$a, not its own commit"
  done
done

for c in $(printf '%s\n' "$cmds" | grep -E "^[0-9]+ $hsvr_home_re/cli/servers/Stable-" |
  sed -n 's/.*\/Stable-\([0-9a-f]\{40\}\)\/server\/node .*/\1/p' | sort -u || true); do
  echo "running server: Stable-$c"
  wrapped "$c" || [ "$c" = "$pin" ] || w "running server Stable-$c is not a pinned client commit"
done
echo "VS Code processes of this skill: $(skill_pids | wc -l)"
echo "VS Code processes started outside this skill: $(other_pids | wc -l)"
exit $warn
