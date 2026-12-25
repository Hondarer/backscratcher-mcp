#!/bin/bash
# Install code-server from the kit on this (target) machine, create its configuration, copy the
# default settings files that do not exist yet, and install the default extensions that the record
# file does not list yet. It never connects to the network:
# the release archive and extensions come from packages/ in the kit (see download.sh).
# Usage: install.sh [--extension FILE.vsix|ID] [--locale LOCALE] [--prune]
# --locale sets the display language (for example ja); without it the existing setting is kept,
# and a new installation starts in English.
# --prune also deletes the installations (and release archives) of other versions once this one
# is installed; without it they stay. After a successful install the release archive of this
# version is deleted from packages/ because it is no longer needed.

set -euo pipefail
# Every location is under HOME; inside containers it may be unset or read-only for the exec user.
if [[ -z "${HOME:-}" || ! -d "${HOME}" || ! -w "${HOME}" ]]; then
  echo "error: HOME (${HOME:-not set}) must be a writable directory" >&2
  exit 1
fi
# shellcheck source=../lib/common.sh
. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/../lib/common.sh"

usage="usage: $0 [--extension FILE.vsix|ID] [--locale LOCALE] [--prune]"
extension=""
locale=""
prune=0
while [[ $# -gt 0 ]]; do
  case "$1" in
    --extension)
      [[ $# -ge 2 && -z "${extension}" ]] || die "${usage}"
      extension="$2"
      shift 2
      ;;
    --locale)
      [[ $# -ge 2 && -z "${locale}" ]] || die "${usage}"
      locale="$2"
      shift 2
      ;;
    --prune)
      prune=1
      shift
      ;;
    *) die "${usage}" ;;
  esac
done

# python3, openssl and ss are deliberately not required: minimal closed environments often lack them.
require_cmd tar gzip sha256sum od uname tr df tail cut
type="$(linux_type)" || die "unsupported architecture: $(uname -m) (supported: x86_64, aarch64)"
# The bundled node is linked against glibc; checking its loader first avoids sending and extracting
# the archive on musl-based systems, where node would fail with an obscure "not found".
loader="$(glibc_loader "${type}")"
[[ -e "${loader}" ]] || die "code-server needs glibc: ${loader} not found (musl-based systems such as Alpine are not supported)"

if [[ "${prune}" -eq 1 ]] && code_server_running; then
  die "code-server is running; stop it before --prune"
fi

if code_server_installed; then
  echo "code-server ${CODE_SERVER_VERSION} is already installed: ${BSCS_INSTALL_DIR}"
else
  archive="${BSCS_PACKAGES_DIR}/$(asset_name "${type}")"
  [[ -f "${archive}" ]] || die "release archive not found: ${archive} (run download.sh ${type} on the client and send the kit)"
  file_sha256_matches "${archive}" "$(asset_sha256 "${type}")" || die "SHA-256 mismatch: ${archive}"
  if code_server_running; then
    die "code-server is running; stop it before reinstalling"
  fi
  mkdir -p "${BSCS_LIB_DIR}"
  # Check the space before extracting, so a full disk fails early instead of leaving a partial tree.
  avail_kib="$(free_kib "${BSCS_LIB_DIR}" || true)"
  need_kib=$((CODE_SERVER_INSTALL_MIB * 1024))
  if [[ -n "${avail_kib}" ]] && ((avail_kib < need_kib)); then
    die "not enough disk space in ${BSCS_LIB_DIR}: ${CODE_SERVER_INSTALL_MIB} MiB needed, $((avail_kib / 1024)) MiB available"
  fi
  tmp="$(mktemp -d "${BSCS_LIB_DIR}/.extract.XXXXXX")"
  trap 'rm -rf "${tmp}"' EXIT
  tar -C "${tmp}" -xzf "${archive}" || die "failed to extract ${archive}"
  [[ -d "${tmp}/code-server-${CODE_SERVER_VERSION}-${type}" ]] || die "unexpected archive layout: ${archive}"
  rm -rf "${BSCS_INSTALL_DIR}"
  mv "${tmp}/code-server-${CODE_SERVER_VERSION}-${type}" "${BSCS_INSTALL_DIR}"
  rm -rf "${tmp}"
  trap - EXIT
  echo "installed code-server ${CODE_SERVER_VERSION} (${type}): ${BSCS_INSTALL_DIR}"
fi

mkdir -p "${BSCS_USER_DATA_DIR}" "${BSCS_EXTENSIONS_DIR}" "${BSCS_CONFIG_DIR}"
chmod 700 "${BSCS_CONFIG_DIR}"
if [[ -f "${BSCS_CONFIG_FILE}" ]]; then
  echo "keeping the existing configuration: ${BSCS_CONFIG_FILE}"
else
  # The password is never printed: tool output stays in the agent's conversation. The agent copies
  # the configuration to the client with transfer_pull instead.
  password="$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')"
  (
    umask 077
    printf '%s\n' \
      "bind-addr: 127.0.0.1:${CODE_SERVER_PORT_FIRST}" \
      "auth: password" \
      "password: ${password}" \
      "cert: false" \
      "disable-telemetry: true" \
      "disable-update-check: true" >"${BSCS_CONFIG_FILE}"
  )
  chmod 600 "${BSCS_CONFIG_FILE}"
  echo "created the configuration with a new password: ${BSCS_CONFIG_FILE}"
fi

# Default settings are placed only where no file exists, so changes made in code-server survive.
for file in User/settings.json Machine/settings.json; do
  target="${BSCS_USER_DATA_DIR}/${file}"
  if [[ -e "${target}" ]]; then
    echo "keeping existing ${file}"
  else
    mkdir -p "$(dirname "${target}")"
    cp "${BSCS_DEFAULTS_DIR}/${file}" "${target}"
    echo "installed default ${file}"
  fi
done

# Each default extension is installed once; the record keeps those the user removed from coming
# back, and leaves out those download skipped, so a later kit with them installs them.
apply_default_extensions "${type}"

if [[ -n "${extension}" ]]; then
  code_server_cli --install-extension "${extension}" --force
fi

# Extensions installed with the CLI are not registered as language packs, so switching the display
# language would need a marketplace reinstall (network access). Register them on every run; with
# --locale, also set the display language in User/argv.json.
lp_args=("${BSCS_USER_DATA_DIR}" "${BSCS_EXTENSIONS_DIR}")
[[ -z "${locale}" ]] || lp_args+=(--locale "${locale}")
"${BSCS_INSTALL_DIR}/lib/node" "${BSCS_ROOT}/scripts/lib/language-packs.mjs" "${lp_args[@]}" ||
  die "failed to register language packs"

# The installation succeeded: the archive is no longer needed (about 300 MiB).
archive="${BSCS_PACKAGES_DIR}/$(asset_name "${type}")"
if [[ -f "${archive}" ]]; then
  rm -f "${archive}"
  echo "removed the release archive: ${archive}"
fi
if [[ "${prune}" -eq 1 ]]; then
  prune_other_versions
fi

echo "configuration: ${BSCS_CONFIG_FILE}"
echo "version: $(code_server_cli --version | head -n 1)"
