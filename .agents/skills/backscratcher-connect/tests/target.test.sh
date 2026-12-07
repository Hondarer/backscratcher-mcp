#!/bin/sh
# shellcheck disable=SC1003,SC2016 # literal $ and backslashes in the expected paths
# Offline test for the pure functions of backscratcher-connect/scripts/target.sh: os_of_type, safe_path,
# path_chars and version_of.
# Usage: sh tests/target.test.sh
set -eu
SKILL=$(cd "$(dirname "$0")/.." && pwd)
dir=$SKILL/scripts
# shellcheck source=../scripts/ps.sh
. "$dir/ps.sh"
# shellcheck source=../scripts/lib/posix.sh
. "$dir/lib/posix.sh"
# shellcheck source=../scripts/target.sh
. "$dir/target.sh"
fails=0
ok() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fails=$((fails + 1)); }

for t in linux-amd64:linux linux-arm64:linux windows-amd64:windows windows-arm64:windows; do
	if [ "$(os_of_type "${t%%:*}")" = "${t#*:}" ]; then ok "os_of_type ${t%%:*}"; else bad "os_of_type ${t%%:*}"; fi
done
for t in darwin-arm64 linux '' linux-riscv64; do
	if os_of_type "$t" >/dev/null; then bad "os_of_type accepted '$t'"; else ok "os_of_type rejects '$t'"; fi
done

# safe_path OS PATH (want: ok or no)
sp() {
	if safe_path "$1" "$2"; then got=ok; else got=no; fi
	if [ "$got" = "$3" ]; then ok "safe_path $1 '$2' is $3"; else bad "safe_path $1 '$2' is $got, want $3"; fi
}
sp linux /tmp/backscratcher-1000/backscratcher ok
sp linux .local/bin/backscratcher ok
sp linux ~/bin/x+y@z:1_2.3 ok
sp linux '' no
sp linux -rf no
sp linux '/tmp/a b' no
sp linux '/tmp/a;b' no
sp linux '/tmp/$(id)' no
sp linux '/tmp/a`b`' no
sp linux "/tmp/a'b" no
sp linux '/tmp/a"b' no
sp linux '/tmp/a%b' no
sp linux '/tmp/a*' no
sp linux '/tmp/a\b' no
sp linux '/tmp/a&b' no
sp linux '/tmp/a|b' no
sp linux '/tmp/a>b' no
sp windows 'C:/Users/u/x.exe' ok
sp windows 'C:\Users\u\x.exe' ok
sp windows '-x' no
sp windows 'C:/a b/x.exe' no
sp windows 'C:/a$b' no
sp windows "C:/a'b" no
sp windows 'C:/a%b%' no
sp windows 'C:/a&b' no

if [ "$(path_chars windows)" = '. _ / : ~ + @ - \' ] && [ "$(path_chars linux)" = '. _ / : ~ + @ -' ]; then ok "path_chars lists the accepted characters"; else bad "path_chars"; fi

vo() { # vo TEXT WANT
	got=$(version_of "$1")
	if [ "$got" = "$2" ]; then ok "version_of '$2'"; else bad "version_of gives '$got', want '$2'"; fi
}
vo 'backscratcher v1.2.3' v1.2.3
vo 'backscratcher v1.2.3-4-gabc1234' v1.2.3-4-gabc1234
vo "$(printf 'warning\r\nbackscratcher dev\r\n')" dev
vo "$(printf 'backscratcher first\nbackscratcher second\n')" first
vo 'something else' ''
vo 'not backscratcher v1' ''
[ "$fails" -eq 0 ]
