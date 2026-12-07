#!/bin/bash
# Remove code-server installed by install.sh. Settings, user data, extensions and the kit stay
# unless --purge is given; --purge also removes the session socket folder under /tmp that start.sh
# may have created. Stop code-server (job_stop) first.
# Usage: uninstall.sh [--purge]

set -euo pipefail
# shellcheck source=../lib/common.sh
. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/../lib/common.sh"

purge=0
case "${1:-}" in
  "") ;;
  --purge) purge=1 ;;
  *) die "usage: $0 [--purge]" ;;
esac

if code_server_running; then
  die "code-server is running; stop it (job_stop) before uninstalling"
fi

rm -rf "${HSCS_LIB_DIR}"
echo "removed code-server: ${HSCS_LIB_DIR}"

if [[ "${purge}" -eq 1 ]]; then
  # The kit, including this script, lives under the data folder; bash keeps reading it after removal.
  rm -rf "${HSCS_CONFIG_DIR}" "${HSCS_DATA_DIR}"
  # Only the files code-server wrote outside --user-data-dir; the folder may be shared.
  rm -rf "${HSCS_SHARED_DATA_DIR}/coder-logs"
  rm -f "${HSCS_SHARED_DATA_DIR}/heartbeat"
  # The session socket that start.sh places outside the data folder when HOME is long (see start.sh).
  rm -f "${XDG_RUNTIME_DIR:-/nonexistent}/${HSCS_NAME}-ipc.sock"
  sock_dir="/tmp/${HSCS_NAME}-$(id -u)"
  if [[ -d "${sock_dir}" && ! -L "${sock_dir}" && -O "${sock_dir}" ]]; then
    rm -rf "${sock_dir}"
  fi
  rmdir "${HSCS_SHARED_DATA_DIR}" 2>/dev/null || true
  echo "removed the configuration, user data, extensions and kit"
else
  echo "kept the configuration, user data, extensions and kit (use --purge to remove them)"
fi
