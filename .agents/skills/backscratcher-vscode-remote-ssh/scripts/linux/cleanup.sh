#!/bin/sh
# Stop the VS Code Server that this skill's Remote - SSH sessions leave running and remove its runtime
# files in the temporary directory. A VS Code Server that the user started with an ordinary
# Remote - SSH connection under the same HOME (one without the mark, see common.sh) is left running.
# The server outlives the backscratcher session, so run this at the start (start.sh does) and at the end.
# Usage: cleanup.sh [--purge]
#   --purge also deletes ~/.vscode-server (placed versions, extensions, user data) and this skill's
#   folder (kit, sshd configuration and keys). ~/.copilot is left alone because Copilot CLI shares it.
#   It deletes nothing when a VS Code Server started outside this skill runs, or when
#   ~/.vscode-server holds a version that place.sh did not place.
set -eu
# shellcheck source=common.sh
. "$(cd "$(dirname "$0")" && pwd)/common.sh"
# The process checks below rely on procps (pgrep, pkill, ps). Without them every check would find no
# process and report that VS Code is not running, so fail first.
require_cmd pgrep pkill ps

uid=$(id -u)
if [ "${1:-}" = "--purge" ]; then
  others=$(other_pids)
  unplaced=$(unplaced_versions)
  if [ -n "$others" ] || [ -n "$unplaced" ]; then
    echo "error: nothing purged: $HSVR_VSCODE_DIR may be in use outside this skill" >&2
    if [ -n "$others" ]; then
      echo "VS Code Server started outside this skill is running; close those VS Code windows first:" >&2
      # shellcheck disable=SC2086 # one PID per word
      show_pids $others
    fi
    for v in $unplaced; do
      echo "  $v is not placed by place.sh (an ordinary Remote - SSH connection or start.sh --commit downloaded it)" >&2
    done
    [ -z "$unplaced" ] ||
      echo "Remove $HSVR_VSCODE_DIR yourself if no ordinary Remote - SSH connection uses it." >&2
    exit 1
  fi
fi

pids=$(skill_pids)
if [ -n "$pids" ]; then
  # shellcheck disable=SC2086 # one PID per word
  kill $pids 2>/dev/null || true
  sleep 2
  pids=$(skill_pids)
  # shellcheck disable=SC2086
  [ -z "$pids" ] || kill -9 $pids 2>/dev/null || true
fi
echo "VS Code Server processes of this skill left: $(skill_pids | wc -l)"
n=$(other_pids | wc -l)
[ "$n" -eq 0 ] || echo "VS Code Server processes started outside this skill (left running): $n"
# Sockets and folders that the server, the agent host and the terminals create in the temporary
# directory. Removed only when no VS Code Server of this HOME is left, since they are named by
# random IDs rather than by HOME.
if vscode_running; then
  echo "kept $HSVR_TMP_DIR entries: VS Code Server processes are still running" >&2
else
  n=$(find "$HSVR_TMP_DIR" -maxdepth 1 -user "$uid" \( -name 'code-*' -o -name 'vscode-*' \) | wc -l)
  find "$HSVR_TMP_DIR" -maxdepth 1 -user "$uid" \( -name 'code-*' -o -name 'vscode-*' \) -exec rm -rf {} +
  echo "removed $HSVR_TMP_DIR entries: $n"
fi

if [ "${1:-}" = "--purge" ]; then
  du -sh "$HSVR_VSCODE_DIR" "$HSVR_DATA_DIR" 2>/dev/null || true
  rm -rf "$HSVR_VSCODE_DIR" "$HSVR_DATA_DIR"
  echo "purged $HSVR_VSCODE_DIR and $HSVR_DATA_DIR"
fi
