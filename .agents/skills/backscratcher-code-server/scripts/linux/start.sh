#!/bin/bash
# Run code-server in the foreground on 127.0.0.1 (start it with backscratcher's job_start).
# It listens on loopback only because it is reached through backscratcher's port forwarding.
# CODE_SERVER_WORKSPACE selects the folder to open (default: the home directory).
# It listens on the first free port from CODE_SERVER_PORT_FIRST to CODE_SERVER_PORT_LAST (version.env);
# CODE_SERVER_PORT pins a single port instead. The agent reads the port from code-server's
# "HTTP server listening on" line and forwards to it.
# code-server's session socket (where its extension host registers browser windows) defaults to
# <user-data-dir>/code-server-ipc.sock. A Unix socket path holds at most 107 bytes on Linux, so when
# a long HOME makes that path longer, the socket goes to XDG_RUNTIME_DIR or, without it, to a
# private folder /tmp/backscratcher-code-server-<uid>. If that folder is unsafe, code-server keeps the
# default path and only warns that it cannot create the socket.

set -euo pipefail
# shellcheck source=../lib/common.sh
. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/../lib/common.sh"

[[ $# -eq 0 ]] || die "usage: $0 (no arguments)"
workspace="${CODE_SERVER_WORKSPACE:-${HOME}}"

code_server_installed || die "code-server is not installed; run install.sh first"
[[ -f "${BSCS_CONFIG_FILE}" ]] || die "configuration not found: ${BSCS_CONFIG_FILE}; run install.sh first"
[[ -d "${workspace}" ]] || die "workspace folder not found: ${workspace}"
# Explicit selection only. The normal installation and its running sessions are untouched.
case "${BACKSCRATCHER_CODE_SERVER_REMOTE_DNS:-0}" in
  0) ;;
  1)
    "${BSCS_INSTALL_DIR}/lib/node" "${BSCS_ROOT}/scripts/linux/remote-dns/session.mjs"
    bash "${BSCS_ROOT}/scripts/linux/prepare-remote-dns.sh"
    BSCS_BIN="${BSCS_INSTALL_DIR}-remote-dns-v1/bin/code-server"
    ;;
  *) die "BACKSCRATCHER_CODE_SERVER_REMOTE_DNS must be 0 or 1" ;;
esac

# A port counts as in use when a connection to it succeeds. python3 and ss are not required on the target.
port_in_use() { (: <>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }
if [[ -n "${CODE_SERVER_PORT:-}" ]]; then
  port="${CODE_SERVER_PORT}"
  ! port_in_use "${port}" || die "port ${port} on 127.0.0.1 is already in use"
else
  port=""
  for ((p = CODE_SERVER_PORT_FIRST; p <= CODE_SERVER_PORT_LAST; p++)); do
    if ! port_in_use "${p}"; then
      port="${p}"
      break
    fi
  done
  [[ -n "${port}" ]] || die "no free port in ${CODE_SERVER_PORT_FIRST}-${CODE_SERVER_PORT_LAST} on 127.0.0.1"
fi

# Prints the session socket to use instead of the default, or nothing to keep the default.
session_socket() {
  local LC_ALL=C dir owner
  local socket="${BSCS_USER_DATA_DIR}/code-server-ipc.sock"
  ((${#socket} > 107)) || return 0
  if [[ -n "${XDG_RUNTIME_DIR:-}" && -d "${XDG_RUNTIME_DIR}" ]]; then
    echo "${XDG_RUNTIME_DIR%/}/${BSCS_NAME}-ipc.sock"
    return 0
  fi
  dir="/tmp/${BSCS_NAME}-$(id -u)"
  # Another user could replace or read a folder they own or can write to. A folder that its group can
  # write is always refused, even when the group is the user's private group.
  if [[ -L "${dir}" ]]; then
    echo "warning: unsafe directory (symbolic link): ${dir}; keeping the default session socket" >&2
    return 0
  fi
  if [[ ! -d "${dir}" ]] && ! mkdir -m 700 "${dir}" 2>/dev/null; then
    echo "warning: cannot create ${dir}; keeping the default session socket" >&2
    return 0
  fi
  local mode
  read -r mode _ owner _ <<<"$(ls -ldn "${dir}")"
  case "${mode}" in
  ?????w????* | ????????w?*)
    echo "warning: unsafe directory (writable by group or others): ${dir}; keeping the default session socket" >&2
    return 0
    ;;
  esac
  if [[ "${owner}" != "$(id -u)" && "${owner}" != 0 ]]; then
    echo "warning: unsafe directory (owned by uid ${owner}): ${dir}; keeping the default session socket" >&2
    return 0
  fi
  echo "${dir}/ipc.sock"
}
session_args=()
socket="$(session_socket)"
if [[ -n "${socket}" ]]; then
  session_args=(--session-socket "${socket}")
fi

echo "starting code-server ${CODE_SERVER_VERSION} on 127.0.0.1:${port}"
echo "workspace: ${workspace}"
echo "configuration: ${BSCS_CONFIG_FILE}"
[[ -z "${socket}" ]] || echo "session socket: ${socket} (the default path exceeds the Unix socket limit)"
# Inside a VS Code terminal these make code-server hand over to that VS Code instead of listening.
unset VSCODE_IPC_HOOK_CLI ELECTRON_RUN_AS_NODE
# Requests from terminals and extensions to the target itself must not go through the client proxy.
apply_no_proxy
cd "${workspace}"
exec "${BSCS_BIN}" --config "${BSCS_CONFIG_FILE}" --bind-addr "127.0.0.1:${port}" \
  --auth password --ignore-last-opened --user-data-dir "${BSCS_USER_DATA_DIR}" \
  --extensions-dir "${BSCS_EXTENSIONS_DIR}" ${session_args[@]+"${session_args[@]}"} "${workspace}"
