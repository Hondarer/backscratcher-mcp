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
win_ok="1=C:/Users/u/AppData/Local/Temp/backscratcher/backscratcher.exe 2=C:/Users/u/AppData/Local/Programs/backscratcher/backscratcher.exe list=C:/Users/u/AppData/Local/Temp/backscratcher/backscratcher.exe C:/Users/u/AppData/Local/Programs/backscratcher/backscratcher.exe"
FAKE_WINDOWS_OUT=$(printf 'C:\\Users\\u\\AppData\\Local\\Temp\r\nC:\\Users\\u\\AppData\\Local\r\n')
export FAKE_WINDOWS_OUT
: >"$T/calls"
got=$(dp windows 0)
if [ "$got" = "$win_ok" ]; then ok "default_paths windows lists both candidates in order"; else bad "default_paths windows: $got"; fi
if [ "$(wc -l <"$T/calls" | tr -d ' ')" = 1 ]; then ok "default_paths windows asks the target once"; else bad "default_paths windows made $(wc -l <"$T/calls") calls"; fi
# The call is one PowerShell script that converts values with a space to short names.
ps_text=$(sed -n 's/^powershell .* -EncodedCommand //p' "$T/calls" | base64 -d | iconv -f UTF-16LE -t UTF-8)
case $ps_text in
*ShortPath*NOSHORTNAME*) ok "the PowerShell script converts to short names" ;;
*) bad "the PowerShell script has no short name conversion" ;;
esac
got=$(dp windows 1)
if [ "$got" = "1= 2=C:/Users/u/AppData/Local/Programs/backscratcher/backscratcher.exe list=C:/Users/u/AppData/Local/Programs/backscratcher/backscratcher.exe" ]; then ok "default_paths windows persistent lists only the second candidate"; else bad "default_paths windows persistent: $got"; fi
# A user name with a space: the target returns the short names, which pass safe_path.
FAKE_WINDOWS_OUT=$(printf 'C:\\Users\\TESTUS~1\\AppData\\Local\\Temp\\\r\nC:\\Users\\TESTUS~1\\AppData\\Local\r\n')
got=$(dp windows 0)
if [ "$got" = "1=C:/Users/TESTUS~1/AppData/Local/Temp/backscratcher/backscratcher.exe 2=C:/Users/TESTUS~1/AppData/Local/Programs/backscratcher/backscratcher.exe list=C:/Users/TESTUS~1/AppData/Local/Temp/backscratcher/backscratcher.exe C:/Users/TESTUS~1/AppData/Local/Programs/backscratcher/backscratcher.exe" ]; then ok "default_paths windows keeps short names"; else bad "default_paths windows short names: $got"; fi
if safe_path windows 'C:/Users/TESTUS~1/AppData/Local/Programs/backscratcher/backscratcher.exe'; then ok "a short-name path passes safe_path"; else bad "a short-name path fails safe_path"; fi
# No short name for %TEMP%: that candidate is skipped (with a message), the other stays.
FAKE_WINDOWS_OUT=$(printf 'NOSHORTNAME\r\nC:\\Users\\u\\AppData\\Local\r\n')
got=$(dp windows 0)
if [ "$got" = "1= 2=C:/Users/u/AppData/Local/Programs/backscratcher/backscratcher.exe list=C:/Users/u/AppData/Local/Programs/backscratcher/backscratcher.exe" ] && grep -q '^skipped %TEMP%: .*no short' "$T/dperr"; then ok "a candidate without a short name is skipped with a message"; else bad "skip of %TEMP%: $got $(cat "$T/dperr")"; fi
got=$(dp windows 1)
if [ "$got" = "1= 2=C:/Users/u/AppData/Local/Programs/backscratcher/backscratcher.exe list=C:/Users/u/AppData/Local/Programs/backscratcher/backscratcher.exe" ] && [ ! -s "$T/dperr" ]; then ok "persistent does not mention %TEMP%"; else bad "persistent with %TEMP% skipped: $got"; fi
FAKE_WINDOWS_OUT=$(printf 'C:\\Users\\u\\AppData\\Local\\Temp\r\nNOSHORTNAME\r\n')
got=$(dp windows 0)
if [ "$got" = "1=C:/Users/u/AppData/Local/Temp/backscratcher/backscratcher.exe 2= list=C:/Users/u/AppData/Local/Temp/backscratcher/backscratcher.exe" ] && grep -q '^skipped %LOCALAPPDATA%' "$T/dperr"; then ok "%LOCALAPPDATA% without a short name is skipped"; else bad "skip of %LOCALAPPDATA%: $got"; fi
# Nothing usable: a message that asks for REMOTE_PATH without spaces, and a failure.
FAKE_WINDOWS_OUT=$(printf 'NOSHORTNAME\r\nNOSHORTNAME\r\n')
got=$(dp windows 0)
if [ "$got" = failed ] && grep -q 'give REMOTE_PATH, a path without spaces' "$T/dperr"; then ok "no usable candidate asks for REMOTE_PATH without spaces"; else bad "no usable candidate: $got"; fi
got=$(dp windows 1)
if [ "$got" = failed ]; then ok "persistent without a usable candidate fails"; else bad "persistent without a usable candidate: $got"; fi
FAKE_WINDOWS_OUT=
got=$(dp windows 0)
if [ "$got" = failed ] && grep -q 'could not determine' "$T/dperr"; then ok "default_paths windows fails when the target gives no paths"; else bad "default_paths windows without output: $got"; fi
[ "$fails" -eq 0 ]
