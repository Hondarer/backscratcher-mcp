#!/bin/sh
# Shared helper for deploy.sh, status.sh and uninstall.sh; sourced, not run. Needs ps.sh and lib/posix.sh
# to be sourced first, and $dir (the directory of the scripts).
#
# os_of_type TYPE        prints linux or windows for a platform from detect.sh (fails for others)
# detect_os ROUTE        prints "TYPE OS" for the target of ROUTE (runs detect.sh)
# safe_path OS PATH      succeeds for a target path that the shells of the target treat as plain text
# path_chars OS          prints the characters that safe_path accepts, for messages
# default_paths ROUTE OS [PERSISTENT]
#                        sets default_path_1 and default_path_2: the user-owned paths that deploy.sh tries in
#                        order (Linux: /tmp/backscratcher-<uid>/backscratcher, .local/bin/backscratcher;
#                        Windows: %TEMP%/backscratcher/backscratcher.exe,
#                        %LOCALAPPDATA%/Programs/backscratcher/backscratcher.exe), and default_list: the
#                        candidates to use, separated by spaces. With PERSISTENT=1 only the second one
#                        (the one that survives a reboot) is used, and default_path_1 is empty. Fails with
#                        a message when no candidate is usable. On Windows, a directory whose path contains
#                        a space is converted to its 8.3 short name inside the same PowerShell call (a
#                        candidate without a short name is skipped, with a message), so that the path stays
#                        within what safe_path accepts and is placed unquoted in commands. The paths that
#                        deploy.sh prints and registers are the short-name form.
# select_paths ROUTE OS PERSISTENT [PATH]
#                        sets paths, the candidate paths as a space-separated list: PATH alone when given
#                        (returns 2 with a message when safe_path rejects it), otherwise the default_list
#                        entries that pass safe_path (a rejected one is skipped with a message; returns 1
#                        when default_paths fails or no candidate is left). The caller decides how many
#                        candidates to use.
# version_of TEXT        prints the version in the first "backscratcher <version>" line of TEXT

os_of_type() {
	case $1 in
	linux-amd64 | linux-arm64) echo linux ;;
	windows-amd64 | windows-arm64) echo windows ;;
	*) return 1 ;;
	esac
}

# shellcheck disable=SC2154 # $dir is set by the sourcing script
detect_os() {
	_t=$("$dir/detect.sh" "$1" | head -n 1) || return 1
	[ -n "$_t" ] || return 1
	_o=$(os_of_type "$_t") || return 1
	echo "$_t $_o"
}

select_paths() {
	paths=
	if [ $# -ge 4 ]; then
		safe_path "$2" "$4" || {
			echo "invalid path $4: it may contain only letters, digits and $(path_chars "$2"), and must not start with -" >&2
			return 2
		}
		paths=$4
		return 0
	fi
	default_paths "$1" "$2" "$3" || return 1
	for _c in $default_list; do
		if safe_path "$2" "$_c"; then
			paths="$paths${paths:+ }$_c"
		else
			echo "skipped $_c: the path may contain only letters, digits and $(path_chars "$2"), and must not start with -" >&2
		fi
	done
	[ -n "$paths" ] || return 1
}

# The target path is placed unquoted in commands for the POSIX shell, cmd and PowerShell, so only
# characters that none of them treats specially are accepted; a leading - would make the path an option
# of rm, mkdir or dirname. Windows paths may also use \.
path_chars() {
	case $1 in
	windows) printf '%s\n' ". _ / : ~ + @ - \\" ;;
	*) echo '. _ / : ~ + @ -' ;;
	esac
}

safe_path() {
	case $2 in
	'' | -*) return 1 ;;
	esac
	case $1 in
	windows) case $2 in *[!A-Za-z0-9._/:~+@\\-]*) return 1 ;; esac ;;
	*) case $2 in *[!A-Za-z0-9._/:~+@-]*) return 1 ;; esac ;;
	esac
}

# shellcheck disable=SC2034 # default_path_1, default_path_2 and default_list are read by the sourcing script
default_paths() {
	_persistent=${3:-0}
	case $2 in
	linux)
		default_path_2=.local/bin/backscratcher
		if [ "$_persistent" = 1 ]; then
			default_path_1=
		else
			_uid=$("$dir/remote.sh" "$1" 'id -u' </dev/null | tr -dc '0-9')
			if [ -z "$_uid" ]; then
				echo "could not determine the user ID on the target" >&2
				return 1
			fi
			default_path_1=/tmp/backscratcher-$_uid/backscratcher
		fi
		;;
	windows)
		# One PowerShell call gives both directories. A value with a space (a user name such as "Test User")
		# is converted to its 8.3 short name, because the path is placed unquoted in commands (a directory
		# that does not exist yet keeps its name after the short name of its nearest existing parent); a
		# value that still has a space (the volume has no short names) is reported as the word NOSHORTNAME.
		# The text is PowerShell: $ must reach the target unexpanded, and it has no single quotes.
		# shellcheck disable=SC2016
		_ps='$fso = New-Object -ComObject Scripting.FileSystemObject
function Get-Plain($p) {
	if (-not $p) { return "" }
	$p = $p.TrimEnd("\")
	if ($p -notmatch "\s") { return $p }
	$rest = ""
	while ($p -and -not (Test-Path -LiteralPath $p)) { $rest = "\" + (Split-Path -Leaf $p) + $rest; $p = Split-Path -Parent $p }
	try { $p = $fso.GetFolder($p).ShortPath } catch {}
	$p = $p + $rest
	if (-not $p -or $p -match "\s") { return "NOSHORTNAME" }
	return $p
}
Get-Plain ([IO.Path]::GetTempPath())
Get-Plain $env:LOCALAPPDATA'
		_out=$("$dir/remote.sh" "$1" "$(ps_encode "$_ps")" </dev/null | tr -d '\r' | tr '\134' '/')
		_temp=$(printf '%s\n' "$_out" | sed -n 1p | sed 's:/*$::')
		_appdata=$(printf '%s\n' "$_out" | sed -n 2p | sed 's:/*$::')
		if [ -z "$_appdata" ] || { [ "$_persistent" != 1 ] && [ -z "$_temp" ]; }; then
			echo "could not determine %TEMP% and %LOCALAPPDATA% on the target (output: ${_out:-none})" >&2
			return 1
		fi
		if [ "$_temp" = NOSHORTNAME ]; then
			[ "$_persistent" = 1 ] || echo "skipped %TEMP%: its path contains a space and the target has no short (8.3) name for it" >&2
			_temp=
		fi
		if [ "$_appdata" = NOSHORTNAME ]; then
			echo "skipped %LOCALAPPDATA%: its path contains a space and the target has no short (8.3) name for it" >&2
			_appdata=
		fi
		default_path_1=
		default_path_2=
		[ -z "$_temp" ] || default_path_1=$_temp/backscratcher/backscratcher.exe
		[ -z "$_appdata" ] || default_path_2=$_appdata/Programs/backscratcher/backscratcher.exe
		[ "$_persistent" != 1 ] || default_path_1=
		;;
	esac
	default_list=
	for _c in "$default_path_1" "$default_path_2"; do
		[ -z "$_c" ] || default_list="$default_list${default_list:+ }$_c"
	done
	if [ -z "$default_list" ]; then
		echo "no usable default location on the target; give REMOTE_PATH, a path without spaces that the user owns" >&2
		return 1
	fi
}

version_of() {
	printf '%s\n' "$1" | tr -d '\r' | sed -n 's/^backscratcher \(.*\)$/\1/p' | head -n 1
}
