#!/bin/bash
# Shared settings and helpers for the backscratcher-code-server Linux scripts; sourced, not run.
# Derived from Hondarer/code-server-launcher (MIT License). download.sh also runs on macOS
# clients, so this file stays compatible with bash 3.2.

# The settings below are used by the scripts that source this file, not by this file itself.
# shellcheck disable=SC2034
BSCS_NAME="backscratcher-code-server"
BSCS_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

# die, require_cmd, sha256_of and free_kib come from the shared helpers (a copy of scripts/skill-lib/posix.sh).
# shellcheck source=posix.sh
. "${BSCS_ROOT}/scripts/lib/posix.sh"
# shellcheck source=../../version.env
. "${BSCS_ROOT}/version.env"

BSCS_PACKAGES_DIR="${BSCS_ROOT}/packages"
BSCS_DEFAULTS_DIR="${BSCS_ROOT}/defaults"
BSCS_RELEASE_URL="https://github.com/coder/code-server/releases/download/v${CODE_SERVER_VERSION}"

# Locations on the target. They differ from code-server-launcher's, so the two never share an
# installation, settings or extensions.
BSCS_LIB_DIR="${HOME}/.local/lib/${BSCS_NAME}"
BSCS_INSTALL_DIR="${BSCS_LIB_DIR}/code-server-${CODE_SERVER_VERSION}"
BSCS_BIN="${BSCS_INSTALL_DIR}/bin/code-server"
BSCS_DATA_DIR="${HOME}/.local/share/${BSCS_NAME}"
BSCS_USER_DATA_DIR="${BSCS_DATA_DIR}/user-data"
BSCS_EXTENSIONS_DIR="${BSCS_DATA_DIR}/extensions"
BSCS_CONFIG_DIR="${HOME}/.config/${BSCS_NAME}"
BSCS_CONFIG_FILE="${BSCS_CONFIG_DIR}/config.yaml"
# The default extensions applied so far, one ID per line (see apply_default_extensions).
BSCS_MARKER="${BSCS_USER_DATA_DIR}/.backscratcher-code-server-defaults"
# code-server writes coder-logs and heartbeat here whatever --user-data-dir says.
BSCS_SHARED_DATA_DIR="${XDG_DATA_HOME:-${HOME}/.local/share}/code-server"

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
  [[ -x "${BSCS_BIN}" && -x "${BSCS_INSTALL_DIR}/lib/node" ]]
}

# The code-server command line with this tool's configuration, settings and extensions.
code_server_cli() {
  "${BSCS_BIN}" --config "${BSCS_CONFIG_FILE}" --user-data-dir "${BSCS_USER_DATA_DIR}" \
    --extensions-dir "${BSCS_EXTENSIONS_DIR}" "$@"
}

# apply_default_extensions TYPE installs the default extensions of the kit for TYPE that the record
# (BSCS_MARKER, one extension ID per line) does not list yet, adding each ID once it is installed.
# An extension in the record is not installed again, so one the user removed stays removed.
# Extensions that download skipped ("# skipped" lines) are not recorded, so the next install with
# a kit that has them installs them.
apply_default_extensions() {
  local dir list installed spec platform sha file id skipped=0
  dir="${BSCS_PACKAGES_DIR}/extensions/$1"
  list="${dir}/resolved-extensions.txt"
  [[ -f "${list}" ]] || die "extension list not found: ${list} (run download.sh $1 on the client and send the kit)"
  touch "${BSCS_MARKER}"
  installed="$(code_server_cli --list-extensions)"
  while read -r spec platform sha file || [[ -n "${spec}" ]]; do
    if [[ "${spec}" == "#" && "${platform}" == "skipped" ]]; then
      skipped=$((skipped + 1))
      continue
    fi
    [[ -z "${spec}" || "${spec}" == \#* ]] && continue
    id="${spec%@*}"
    if grep -Fqix -- "${id}" "${BSCS_MARKER}"; then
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
    printf '%s\n' "${id}" >>"${BSCS_MARKER}"
  done <"${list}"
  if ((skipped > 0)); then
    echo "warning: download skipped ${skipped} default extension(s) (\"# skipped\" lines in ${list}); install again with a kit that has them"
  fi
  echo "default extensions applied"
}

# prune_other_versions deletes every code-server-* installation in BSCS_LIB_DIR except the current
# version and its remote-dns copy, and every release archive of another version in BSCS_PACKAGES_DIR.
prune_other_versions() {
  local path name
  for path in "${BSCS_LIB_DIR}"/code-server-*; do
    [[ -e "${path}" || -L "${path}" ]] || continue
    name="${path##*/}"
    case "${name}" in
      "code-server-${CODE_SERVER_VERSION}" | "code-server-${CODE_SERVER_VERSION}-remote-dns-v1") continue ;;
    esac
    rm -rf "${path}"
    echo "pruned ${path}"
  done
  for path in "${BSCS_PACKAGES_DIR}"/code-server-*.tar.gz; do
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
    if [[ "${cmdline}" == *"--config ${BSCS_CONFIG_FILE} "* && "${cmdline}" != *"--install-extension"* && "${cmdline}" != *"--list-extensions"* ]]; then
      return 0
    fi
  done
  return 1
}

# merge_no_proxy_value CURRENT prints CURRENT with 127.0.0.1, localhost and ::1 appended (comma
# separated, after the existing entries) for each one CURRENT does not list yet. Entries are compared
# after trimming spaces; the existing entries are kept as they are.
merge_no_proxy_value() {
  local merged="$1" entry item found
  local -a items
  for entry in 127.0.0.1 localhost ::1; do
    found=0
    IFS=',' read -r -a items <<<"${merged}," || true
    for item in ${items[@]+"${items[@]}"}; do
      item="${item#"${item%%[![:space:]]*}"}"
      item="${item%"${item##*[![:space:]]}"}"
      if [[ "${item}" == "${entry}" ]]; then
        found=1
        break
      fi
    done
    if ((found == 0)); then
      merged="${merged:+${merged},}${entry}"
    fi
  done
  printf '%s\n' "${merged}"
}

# apply_no_proxy exports NO_PROXY and no_proxy with the loopback entries added when HTTPS_PROXY or
# HTTP_PROXY (either case) is set, so requests to the target itself do not go through the proxy.
# Without a proxy variable it changes nothing.
apply_no_proxy() {
  [[ -n "${HTTPS_PROXY:-}${https_proxy:-}${HTTP_PROXY:-}${http_proxy:-}" ]] || return 0
  NO_PROXY="$(merge_no_proxy_value "${NO_PROXY:-}")"
  no_proxy="$(merge_no_proxy_value "${no_proxy:-}")"
  export NO_PROXY no_proxy
}
