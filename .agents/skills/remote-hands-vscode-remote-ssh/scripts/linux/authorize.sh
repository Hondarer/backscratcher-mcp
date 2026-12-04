#!/bin/sh
# Manage the client public keys of the inner sshd, one per VS Code machine, and print the sshd host
# public key, which the client records in its known_hosts. The host key is created on the first
# run and kept afterwards.
# Usage: authorize.sh add "PUBLIC_KEY_LINE"     add a key (a key already registered stays once)
#        authorize.sh remove "PUBLIC_KEY_LINE"  remove the key with the same type and body
#        authorize.sh list                      print the fingerprints of the registered keys
# Every command ends with the number of registered keys and the host key.
set -eu
# shellcheck source=common.sh
. "$(cd "$(dirname "$0")" && pwd)/common.sh"

usage() {
  echo "usage: authorize.sh add|remove \"PUBLIC_KEY_LINE\" | authorize.sh list" >&2
  exit 2
}
[ $# -ge 1 ] || usage
cmd=$1
shift
case $cmd in
  add | remove) [ $# -eq 1 ] || usage ;;
  list) [ $# -eq 0 ] || usage ;;
  *) usage ;;
esac

require_cmd ssh-keygen
umask 077
mkdir -p "$HSVR_SSHD_DIR"
chmod 700 "$HSVR_SSHD_DIR"
key=$HSVR_SSHD_DIR/ssh_host_ed25519_key
[ -f "$key" ] || ssh-keygen -q -t ed25519 -N '' -C "$HSVR_NAME" -f "$key"
keys=$HSVR_SSHD_DIR/authorized_keys
[ -f "$keys" ] || : >"$keys"
chmod 600 "$keys"

# key_id LINE prints the type and body of a public key line, which identify the key (the comment
# after them may differ).
key_id() {
  set -f
  # shellcheck disable=SC2086 # split the line into its fields
  set -- $1
  set +f
  printf '%s %s\n' "${1:-}" "${2:-}"
}

# check_key LINE: LINE must be one OpenSSH public key that ssh-keygen accepts. It sets fingerprint.
check_key() {
  case $1 in
    *'
'*) die "pass exactly one public key line" ;;
    ssh-ed25519\ * | ecdsa-sha2-*\ * | ssh-rsa\ * | sk-ssh-ed25519@openssh.com\ * | sk-ecdsa-sha2-*\ *) ;;
    *) die "not an OpenSSH public key line: pass the contents of the client's .pub file" ;;
  esac
  printf '%s\n' "$1" >"$keys.check"
  fingerprint=$(ssh-keygen -l -f "$keys.check" 2>/dev/null) ||
    { rm -f "$keys.check"; die "ssh-keygen rejected the public key"; }
  rm -f "$keys.check"
}

# registered ID succeeds when a key whose type and body are ID is registered.
registered() {
  while IFS= read -r line || [ -n "$line" ]; do
    [ "$(key_id "$line")" != "$1" ] || return 0
  done <"$keys"
  return 1
}

# without ID writes the registered keys except the one whose type and body are ID.
without() {
  while IFS= read -r line || [ -n "$line" ]; do
    [ -n "$line" ] || continue
    [ "$(key_id "$line")" = "$1" ] || printf '%s\n' "$line"
  done <"$keys"
}

case $cmd in
  add)
    check_key "$1"
    id=$(key_id "$1")
    without "$id" >"$keys.tmp"
    printf '%s\n' "$1" >>"$keys.tmp"
    mv "$keys.tmp" "$keys"
    echo "authorized key: $fingerprint"
    ;;
  remove)
    id=$(key_id "$1")
    registered "$id" || die "the key is not registered"
    without "$id" >"$keys.tmp"
    mv "$keys.tmp" "$keys"
    echo "removed key: $id"
    ;;
  list)
    [ ! -s "$keys" ] || ssh-keygen -l -f "$keys"
    ;;
esac
chmod 600 "$keys"
echo "registered keys: $(grep -c . "$keys" || true)"
echo "host key: $(cat "$key.pub")"
