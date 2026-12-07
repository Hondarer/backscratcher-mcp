#!/bin/bash
# Create/verify an optional patched copy; never modify the original installation.
set -euo pipefail
# shellcheck source=../lib/common.sh
. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/../lib/common.sh"
[[ $# -eq 0 ]] || die "usage: $0 (no arguments)"
code_server_installed || die "code-server is not installed; run install.sh first"
type="$(linux_type)" || die "unsupported remote DNS patch architecture"
"${BSCS_INSTALL_DIR}/lib/node" "${BSCS_ROOT}/scripts/linux/remote-dns/patch.mjs" \
  "${BSCS_INSTALL_DIR}" "${BSCS_INSTALL_DIR}-remote-dns-v1" "${type}"
