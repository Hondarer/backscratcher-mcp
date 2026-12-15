#!/bin/sh
# shellcheck disable=SC1003,SC2016 # literal $ and backslashes in the expected paths
# Offline test for backscratcher-connect/scripts/target.sh: os_of_type, safe_path, path_chars, version_of and
# default_paths (with a remote.sh stub that answers like the target).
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

# default_paths ROUTE OS [PERSISTENT]. $dir/remote.sh is replaced by a stub that records its calls in $T_CALLS and
# answers 4242 to `id -u`; the PowerShell script is not run here, so for it the stub prints $FAKE_WINDOWS_OUT.
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir "$T/scripts"
cat >"$T/scripts/remote.sh" <<'EOF'
#!/bin/sh
echo "$2" >>"$T_CALLS"
case $2 in
"id -u") echo 4242 ;;
*) printf '%s' "$FAKE_WINDOWS_OUT" ;;
esac
EOF
chmod +x "$T/scripts/remote.sh"
T_CALLS=$T/calls
export T_CALLS
dir=$T/scripts
dp() { # dp OS PERSISTENT: runs default_paths in a subshell and prints its results on one line
	(
		default_paths hop "$1" "$2" 2>"$T/dperr" || { echo failed; exit 0; }
		echo "1=$default_path_1 2=$default_path_2 list=$default_list"
	)
}
: >"$T/calls"
got=$(dp linux 0)
if [ "$got" = "1=/tmp/backscratcher-4242/backscratcher 2=.local/bin/backscratcher list=/tmp/backscratcher-4242/backscratcher .local/bin/backscratcher" ]; then ok "default_paths linux lists both candidates in order"; else bad "default_paths linux: $got"; fi
: >"$T/calls"
got=$(dp linux 1)
if [ "$got" = "1= 2=.local/bin/backscratcher list=.local/bin/backscratcher" ]; then ok "default_paths linux persistent lists only the second candidate"; else bad "default_paths linux persistent: $got"; fi
if [ ! -s "$T/calls" ]; then ok "default_paths linux persistent asks the target nothing"; else bad "default_paths linux persistent made a call"; fi
[ "$fails" -eq 0 ]
