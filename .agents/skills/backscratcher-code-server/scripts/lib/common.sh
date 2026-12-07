#!/bin/bash
# Shared settings and helpers for the backscratcher-code-server Linux scripts; sourced, not run.
# Derived from Hondarer/code-server-launcher (MIT License). download.sh also runs on macOS
# clients, so this file stays compatible with bash 3.2.

# The settings below are used by the scripts that source this file, not by this file itself.
# shellcheck disable=SC2034
HSCS_NAME="backscratcher-code-server"
HSCS_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

# die, require_cmd, sha256_of and free_kib come from the shared helpers (a copy of scripts/skill-lib/posix.sh).
# shellcheck source=posix.sh
. "${HSCS_ROOT}/scripts/lib/posix.sh"
# shellcheck source=../../version.env
. "${HSCS_ROOT}/version.env"

HSCS_PACKAGES_DIR="${HSCS_ROOT}/packages"
HSCS_DEFAULTS_DIR="${HSCS_ROOT}/defaults"
HSCS_RELEASE_URL="https://github.com/coder/code-server/releases/download/v${CODE_SERVER_VERSION}"

# Locations on the target. They differ from code-server-launcher's, so the two never share an
# installation, settings or extensions.
HSCS_LIB_DIR="${HOME}/.local/lib/${HSCS_NAME}"
HSCS_INSTALL_DIR="${HSCS_LIB_DIR}/code-server-${CODE_SERVER_VERSION}"
HSCS_BIN="${HSCS_INSTALL_DIR}/bin/code-server"
HSCS_DATA_DIR="${HOME}/.local/share/${HSCS_NAME}"
HSCS_USER_DATA_DIR="${HSCS_DATA_DIR}/user-data"
HSCS_EXTENSIONS_DIR="${HSCS_DATA_DIR}/extensions"
HSCS_CONFIG_DIR="${HOME}/.config/${HSCS_NAME}"
HSCS_CONFIG_FILE="${HSCS_CONFIG_DIR}/config.yaml"
# The default extensions applied so far, one ID per line (see apply_default_extensions).
HSCS_MARKER="${HSCS_USER_DATA_DIR}/.backscratcher-code-server-defaults"
# code-server writes coder-logs and heartbeat here whatever --user-data-dir says.
HSCS_SHARED_DATA_DIR="${XDG_DATA_HOME:-${HOME}/.local/share}/code-server"

file_sha256_matches() {
  [[ -f "$1" ]] && [[ "$(sha256_of "$1")" == "$2" ]]
}

# asset_name TYPE and asset_sha256 TYPE describe the release archive for linux-amd64,
# linux-arm64 or windows-amd64.
asset_name() {
  echo "code-server-${CODE_SERVER_VERSION}-$1.tar.gz"
}

asset_sha256() {
  case "$1" in
    linux-amd64) echo "${CODE_SERVER_LINUX_AMD64_SHA256}" ;;
    linux-arm64) echo "${CODE_SERVER_LINUX_ARM64_SHA256}" ;;
    windows-amd64) echo "${CODE_SERVER_WINDOWS_AMD64_SHA256}" ;;
    *) return 1 ;;
  esac
}

# glibc_loader prints the dynamic loader that the bundled node of a Linux release type needs.
glibc_loader() {
  case "$1" in
    linux-amd64) echo /lib64/ld-linux-x86-64.so.2 ;;
    linux-arm64) echo /lib/ld-linux-aarch64.so.1 ;;
  esac
}

# linux_type prints the release type for this machine, or fails for an unsupported architecture.
linux_type() {
  case "$(uname -m)" in
    x86_64) echo linux-amd64 ;;
    aarch64 | arm64) echo linux-arm64 ;;
    *) return 1 ;;
  esac
}

code_server_installed() {
  [[ -x "${HSCS_BIN}" && -x "${HSCS_INSTALL_DIR}/lib/node" ]]
}

# The code-server command line with this tool's configuration, settings and extensions.
code_server_cli() {
  "${HSCS_BIN}" --config "${HSCS_CONFIG_FILE}" --user-data-dir "${HSCS_USER_DATA_DIR}" \
    --extensions-dir "${HSCS_EXTENSIONS_DIR}" "$@"
}

# apply_default_extensions TYPE installs the default extensions of the kit for TYPE that the record
# (HSCS_MARKER, one extension ID per line) does not list yet, adding each ID once it is installed.
# An extension in the record is not installed again, so one the user removed stays removed.
# Extensions that download skipped ("# skipped" lines) are not recorded, so the next install with
# a kit that has them installs them.
apply_default_extensions() {
  local dir list installed spec platform sha file id skipped=0
  dir="${HSCS_PACKAGES_DIR}/extensions/$1"
  list="${dir}/resolved-extensions.txt"
  [[ -f "${list}" ]] || die "extension list not found: ${list} (run download.sh $1 on the client and send the kit)"
  touch "${HSCS_MARKER}"
  installed="$(code_server_cli --list-extensions)"
  while read -r spec platform sha file || [[ -n "${spec}" ]]; do
    if [[ "${spec}" == "#" && "${platform}" == "skipped" ]]; then
      skipped=$((skipped + 1))
      continue
    fi
    [[ -z "${spec}" || "${spec}" == \#* ]] && continue
    id="${spec%@*}"
    if grep -Fqix -- "${id}" "${HSCS_MARKER}"; then
      continue
    fi
    if printf '%s\n' "${installed}" | grep -Fqix -- "${id}"; then
      echo "default extension already installed: ${id}"
    else
      file_sha256_matches "${dir}/${file}" "${sha}" || die "SHA-256 mismatch or missing file: ${dir}/${file}"
      code_server_cli --install-extension "${dir}/${file}" --force >/dev/null
      code_server_cli --list-extensions | grep -Fqix -- "${id}" || die "default extension is not installed: ${id}"
      echo "installed default extension: ${spec} (${platform})"
    fi
    printf '%s\n' "${id}" >>"${HSCS_MARKER}"
  done <"${list}"
  if ((skipped > 0)); then
    echo "warning: download skipped ${skipped} default extension(s) (\"# skipped\" lines in ${list}); install again with a kit that has them"
  fi
  echo "default extensions applied"
}

# prune_other_versions deletes every code-server-* installation in HSCS_LIB_DIR except the current
# version and its remote-dns copy, and every release archive of another version in HSCS_PACKAGES_DIR.
prune_other_versions() {
  local path name
  for path in "${HSCS_LIB_DIR}"/code-server-*; do
    [[ -e "${path}" || -L "${path}" ]] || continue
    name="${path##*/}"
    case "${name}" in
      "code-server-${CODE_SERVER_VERSION}" | "code-server-${CODE_SERVER_VERSION}-remote-dns-v1") continue ;;
    esac
    rm -rf "${path}"
    echo "pruned ${path}"
  done
  for path in "${HSCS_PACKAGES_DIR}"/code-server-*.tar.gz; do
    [[ -f "${path}" ]] || continue
    case "${path##*/}" in
      "code-server-${CODE_SERVER_VERSION}-"*) continue ;;
    esac
    rm -f "${path}"
    echo "pruned ${path}"
  done
}

# code_server_running succeeds while a code-server started with this tool's configuration runs.
code_server_running() {
  local p cmdline
  for p in /proc/[0-9]*; do
    [[ "${p#/proc/}" == "$$" ]] && continue
    cmdline="$(tr '\0' ' ' <"${p}/cmdline" 2>/dev/null || true)"
    if [[ "${cmdline}" == *"--config ${HSCS_CONFIG_FILE} "* && "${cmdline}" != *"--install-extension"* && "${cmdline}" != *"--list-extensions"* ]]; then
      return 0
    fi
  done
  return 1
}
