#!/bin/sh
# Deploys the backscratcher binary from ../bin/ to the target over the standard input of the route (SSH hops,
# optionally ending in a container exec; no SFTP or port forwarding).
# Skips upload if the remote binary already matches the local SHA-256 hash. The uploaded temporary file is
# checked against the local hash before it replaces the binary (a file that fails the check is removed and the
# existing binary stays); the installed binary is then executed with `--version`, and removed if execution fails.
#
# Remote commands (each one is an SSH connection or container exec). A Linux target takes three on success:
#   prepare   the user ID, for every candidate path the parent directory (exists, safe, free space) and the
#             SHA-256 of the installed binary and DNS adapter, the glibc dynamic loader, and whether head -c exists
#   transfer  the files that are not up to date, in one standard input (the sizes are in the command, and the
#             target cuts the stream with head -c; one command per file where head -c is missing); each file is
#             written to .new, checked against its SHA-256 and moved into place. Skipped when nothing is sent.
#   verify    --version of the binary, the preload check of the DNS adapter, and the adapter's absolute path
# With detect.sh before and probe.sh after, a first deployment takes five connections and an up-to-date target
# four (tests/ssh-e2e.test.sh checks both limits). A failure (an unusable candidate after the transfer, a
# transfer that breaks, a binary that does not run) may add connections for the cleanup or the next candidate.
# A Windows target takes the commands of query, upload and run per file and is not reduced.
#
# Usage: deploy.sh [--persistent] ROUTE TYPE [REMOTE_PATH]   (ROUTE as in remote.sh)
#   TYPE         target platform from detect.sh (linux-amd64, linux-arm64, windows-amd64, windows-arm64)
#   REMOTE_PATH  destination path on the target: letters, digits and . _ / : ~ + @ - only (and \ on Windows),
#                not starting with -.
#                Defaults to user-owned paths tried in order:
#                  Linux:   /tmp/backscratcher-<uid>/backscratcher, then .local/bin/backscratcher (relative to $HOME)
#                  Windows: %TEMP%/backscratcher/backscratcher.exe, then %LOCALAPPDATA%/Programs/backscratcher/backscratcher.exe
#                A default location that is not usable is skipped.
#   --persistent Use only the second default location (Linux .local/bin/backscratcher, Windows
#                %LOCALAPPDATA%/Programs/backscratcher/backscratcher.exe), which survives a reboot and is
#                not cleaned like /tmp or %TEMP%. Has no effect when REMOTE_PATH is given.
# On Linux, also places the prebuilt remote DNS adapter from ../bin/ beside the binary as libbackscratcher_dns.so
# (used with --remote-dns --remote-dns-library) and checks that the target's dynamic loader can preload it.
# Prints a "dns adapter ..." line, then the deployed target path on the final line for use with probe.sh
# and MCP registration. The final line shows the version that the binary on the target reports with
# --version (not bin/VERSION); when the two differ, a "version differs" line goes to standard error.
# status.sh compares the versions later; uninstall.sh removes what this script placed.
set -eu

persistent=0
for a; do
	case $a in
	--persistent) persistent=1 ;;
	esac
done
# Drop --persistent from the arguments.
n=$#
while [ "$n" -gt 0 ]; do
	a=$1
	shift
	n=$((n - 1))
	[ "$a" = --persistent ] || set -- "$@" "$a"
done
if [ $# -lt 2 ] || [ $# -gt 3 ]; then
	echo "usage: $0 [--persistent] HOST[,HOST...] TYPE [REMOTE_PATH]" >&2
	exit 2
fi
route=$1 type=$2
dir=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=ps.sh
. "$dir/ps.sh"
# shellcheck source=lib/posix.sh
. "$dir/lib/posix.sh"
# shellcheck source=target.sh
. "$dir/target.sh"
bin=$(cd "$dir/.." && pwd)/bin

case $type in
linux-amd64 | linux-arm64) os=linux file=$bin/backscratcher-$type ;;
windows-amd64 | windows-arm64) os=windows file=$bin/backscratcher-$type.exe ;;
*) echo "unknown TYPE: $type (use linux-amd64, linux-arm64, windows-amd64 or windows-arm64)" >&2; exit 2 ;;
esac
if [ ! -f "$file" ]; then
	echo "no such file: $file" >&2
	echo "build it with 'make dist' in the backscratcher-mcp repository (it copies the binaries into this skill)." >&2
	exit 1
fi
version=$(cat "$bin/VERSION" 2>/dev/null || echo unknown)

local_sum=$(sha256_of "$file")

remote() { "$dir/remote.sh" "$route" "$1"; }
hash_of() { tr -d '\r' | tr 'A-F' 'a-f' | grep -oE '[0-9a-f]{64}' | head -n 1; }
# Windows commands are PowerShell scripts sent with -EncodedCommand (ps.sh), so that they do not depend on the
# default shell of sshd (cmd or PowerShell).
# Paths go to Test-Path and Get-FileHash with -LiteralPath, and files are written, moved and removed with
# [IO.File] and [IO.Directory]: the PowerShell file system provider does not find 8.3 short names such as
# C:\Users\BSTEST~1 (which default_paths uses for a profile whose name has a space) in Move-Item and
# Remove-Item, even with -LiteralPath.


# ---- Linux ----------------------------------------------------------------------------------------------
# The single-quoted texts of this section are commands for the target: $ must reach the target unexpanded.

# Functions that the commands of the Linux target define first.
#   sd DIR     succeeds for a directory that no other user could replace or modify (critical under /tmp): it must
#              not be a symlink, must be owned by the current user or root, and must not be writable by others.
#              It may be writable by its group only when that group is the user's private group (the primary group
#              named after the user, as RHEL-family systems create it with umask 002), which no other user
#              belongs to. Otherwise it prints the reason and fails.
#   avail DIR  prints the free KiB of the file system of DIR (nothing when df does not tell)
# shellcheck disable=SC2016
linux_fns='sd() {
	_d=$1
	if [ -L "$_d" ]; then echo "unsafe directory (symbolic link): $_d"; return 1; fi
	set -- $(ls -ldn "$_d")
	if [ "$3" != "$(id -u)" ] && [ "$3" != 0 ]; then echo "unsafe directory (owned by uid $3): $_d"; return 1; fi
	case $1 in ????????w?*) echo "unsafe directory (writable by others): $_d"; return 1 ;; esac
	case $1 in ?????w????*) if [ "$4" != "$(id -g)" ] || [ "$(id -gn)" != "$(id -un)" ]; then echo "unsafe directory (writable by group $4, not the private group of this user): $_d"; return 1; fi ;; esac
	return 0
}
avail() { df -Pk "$1" 2>/dev/null | tail -n 1 | tr -s " " | cut -d" " -f4; }'

# Prints the command of the first remote call. $1 lists the candidate paths (shell words; the default list uses
# the variable uid, which the command sets), $2 is the glibc dynamic loader of the platform.
# shellcheck disable=SC2016
linux_prepare_cmd() {
	printf '%s\n' "$linux_fns"
	printf 'uid=$(id -u)\nloader=%s\nset -- %s\n' "$2" "$1"
	printf '%s\n' 'case $uid in "" | *[!0-9]*) echo nouid ;; *) echo "uid=$uid" ;; esac
if [ "$(printf ab | head -c 1 2>/dev/null)" = a ]; then echo headc=yes; else echo headc=no; fi
if [ -e "$loader" ]; then echo glibc=yes; else echo glibc=no; fi
for p; do
	echo "path=$p"
	d=$(dirname "$p")
	[ -d "$d" ] || continue
	echo dir-exists
	if m=$(sd "$d"); then
		echo "avail=$(avail "$d")"
		echo "bin=$(sha256sum "$p" 2>/dev/null | cut -d" " -f1)"
		echo "adapter=$(sha256sum "$d/libbackscratcher_dns.so" 2>/dev/null | cut -d" " -f1)"
	else
		echo "unsafe=$m"
	fi
done
true'
}

# Prints the command of the transfer call for the binary ($1 = yes) and the DNS adapter ($2 = yes) that are not
# up to date; the standard input holds the binary, then the adapter. Every file but the last is cut with
# head -c SIZE (so the caller sends two files in one call only where head -c exists). Each file is written to
# .new and checked against the expected SHA-256 before it replaces the installed one; a file that fails is
# removed. The output has "writing" once the binary part starts, "bin=<sha256>" and "adapter=<sha256>" after
# the replacements, and the message of a failed check. Failing to place the adapter does not fail the command.
# Variables: path (the binary), size, size_kib, local_sum, lib_kib, lib_sum.
# shellcheck disable=SC2016
linux_transfer_cmd() {
	printf '%s\n' "$linux_fns"
	printf 'p=%s\nd=$(dirname "$p")\na=$d/libbackscratcher_dns.so\n' "$path"
	printf '%s\n' '[ -d "$d" ] || mkdir -p -m 700 "$d" || exit 1
m=$(sd "$d") || { echo "$m" >&2; exit 1; }
room() {
	_a=$(avail "$d")
	case $_a in "" | *[!0-9]*) return 0 ;; esac
	if [ "$_a" -lt "$1" ]; then echo "not enough disk space in $d: $1 KiB needed, $_a KiB available" >&2; return 1; fi
	return 0
}
put() {
	if [ -n "$2" ]; then head -c "$2" >"$1.new"; else cat >"$1.new"; fi && chmod 755 "$1.new" || { rm -f "$1.new"; return 1; }
	got=$(sha256sum "$1.new" | cut -d" " -f1)
	if [ "$got" != "$3" ]; then rm -f "$1.new"; echo "SHA-256 mismatch, the file was not replaced: $got"; return 1; fi
	mv -f "$1.new" "$1" && echo "$4=$(sha256sum "$1" | cut -d" " -f1)"
}'
	if [ "$1" = yes ]; then
		printf 'room %s || exit 1\necho writing\nput "$p" "%s" %s bin || exit 1\n' "$size_kib" "$([ "$2" = yes ] && echo "$size")" "$local_sum"
	fi
	if [ "$2" = yes ]; then
		printf 'if room %s; then echo writing-adapter; put "$a" "" %s adapter; fi\ntrue\n' "$lib_kib" "$lib_sum"
	fi
}

# Prints the command of the verify call: --version of the binary at $1 (each line of its output starts with
# "v:"), and with $2 = yes the preload check of the DNS adapter beside it: "apath=<absolute path>", and
# "preload=<message>" after the adapter is removed again when the loader cannot preload it.
# shellcheck disable=SC2016
linux_verify_cmd() {
	printf 'p=%s\n' "$1"
	printf '%s\n' '"$p" --version 2>&1 | sed "s/^/v:/"'
	if [ "$2" = yes ]; then
		printf 'a=$(cd %s && pwd)/libbackscratcher_dns.so\n' "$(dirname "$1")"
		printf '%s\n' 'echo "apath=$a"
err=$(LD_PRELOAD=$a uname 2>&1 >/dev/null)
if [ -n "$err" ]; then printf "preload=%s\n" "$(printf "%s" "$err" | head -n 1)"; rm -f "$a"; fi
true'
	fi
}

# Prints the command that undoes a failed deployment at $1: removes the binary unless $3 = yes (the installed
# binary stays and only its .new file goes), the DNS adapter and its .new file when $4 = yes, and the directory
# when it is empty and this run made it ($2 = no).
linux_remove_cmd() {
	_rm=$1.new
	[ "$3" = yes ] || _rm="$1 $_rm"
	[ "$4" != yes ] || _rm="$_rm $(dirname "$1")/libbackscratcher_dns.so $(dirname "$1")/libbackscratcher_dns.so.new"
	printf 'rm -f %s; %s' "$_rm" "$([ "$2" = yes ] && echo true || echo "rmdir \$(dirname $1) 2>/dev/null; true")"
}

# The text between "path=$1" and the next "path=" line of the prepare output $prep.
prep_block() { printf '%s\n' "$prep" | awk -v p="path=$1" '$0 == p { f = 1; next } /^path=/ { f = 0 } f'; }
# The value of KEY= in the text $2 (the first one).
prep_field() { printf '%s\n' "$2" | sed -n "s/^$1=//p" | head -n 1; }

# linux_try PATH installs on PATH using the prepare output; succeeds when the deployed binary runs.
linux_try() {
	path=$1
	blk=$(prep_block "$path")
	adir=$(dirname "$path")
	dir_existed=no
	case $blk in *dir-exists*) dir_existed=yes ;; esac
	unsafe=$(prep_field unsafe "$blk")
	if [ -n "$unsafe" ]; then
		echo "$unsafe" >&2
		echo "could not install at $path (SHA-256 local $local_sum, remote unknown)" >&2
		return 1
	fi
	free=$(prep_field avail "$blk")
	bin_sum=$(prep_field bin "$blk")
	ad_sum=$(prep_field adapter "$blk")
	numeric=no
	case $free in "" | *[!0-9]*) ;; *) numeric=yes ;; esac

	need_bin=no status="up to date"
	if [ "$bin_sum" != "$local_sum" ]; then
		need_bin=yes status=deployed
		if [ "$numeric" = yes ] && [ "$free" -lt "$size_kib" ]; then
			echo "not enough disk space in $adir: $size_kib KiB needed, $free KiB available" >&2
			echo "could not install at $path (SHA-256 local $local_sum, remote unknown)" >&2
			return 1
		fi
	fi
	# The DNS adapter: only when it exists in bin/ and the target has glibc's loader. Failing to place it never
	# fails the deployment; without it, --remote-dns compiles one on the target (needs cc).
	need_ad=no ad_there=no ad_status="up to date" ad_msg=
	if [ "$have_lib" != yes ]; then
		ad_msg="dns adapter unavailable: no $(basename "$lib") in bin/ (build it with 'make dns-lib' or use a release archive)"
	elif [ "$glibc" != yes ]; then
		ad_msg="dns adapter unavailable: the target has no glibc ($loader); use --remote-dns with --remote-dns-listen there"
	elif [ "$ad_sum" = "$lib_sum" ]; then
		ad_there=yes
	else
		need_ad=yes
		left=$free
		[ "$need_bin" != yes ] || left=$((free - size_kib))
		if [ "$numeric" = yes ] && [ "$left" -lt "$lib_kib" ]; then
			need_ad=no
			ad_msg="dns adapter unavailable: not enough disk space in $adir"
		fi
	fi

	ad_new=no
	if [ "$need_bin" = yes ] || [ "$need_ad" = yes ]; then
		if [ "$need_bin" = yes ]; then echo "sending backscratcher $version ($type) to $path ..." >&2; fi
		if [ "$need_ad" = yes ]; then echo "sending remote DNS adapter ($type) to $adir/libbackscratcher_dns.so ..." >&2; fi
		want_bin=$need_bin want_ad=$need_ad
		if [ "$need_bin" = yes ] && [ "$need_ad" = yes ] && [ "$headc" != yes ]; then
			want_ad=no
		fi
		linux_send "$want_bin" "$want_ad"
		if [ "$need_bin" = yes ]; then
			remote_sum=$(printf '%s\n' "$t_out" | grep -v '^adapter=' | hash_of || true)
			if [ "$remote_sum" != "$local_sum" ]; then
				echo "could not install at $path (SHA-256 local $local_sum, remote ${remote_sum:-unknown})" >&2
				# Remove the partial file only if upload started (never touch a directory rejected by sd). A binary
				# that was installed before stays: only the .new file is removed.
				case $t_out in *writing*) remote "$(linux_remove_cmd "$path" "$dir_existed" yes no)" </dev/null >/dev/null 2>&1 || true ;; esac
				return 1
			fi
		fi
		if [ "$need_ad" = yes ] && [ "$want_ad" = no ]; then
			linux_send no yes
		fi
		if [ "$need_ad" = yes ]; then
			got=$(printf '%s\n' "$t_out" | sed -n 's/^adapter=//p' | head -n 1)
			if [ "$got" = "$lib_sum" ]; then
				ad_there=yes ad_new=yes ad_status=deployed
			else
				ad_msg="dns adapter unavailable: transfer failed"
				# A command that broke while writing leaves the .new file; one that checked it removed it already.
				case $t_out in
				*"SHA-256 mismatch"*) ;;
				*writing-adapter*) remote "rm -f $adir/libbackscratcher_dns.so.new" </dev/null >/dev/null 2>&1 || true ;;
				esac
			fi
		fi
	fi

	v_out=$(remote "$(linux_verify_cmd "$path" "$ad_there")" </dev/null 2>&1 || true)
	remote_version=$(version_of "$(printf '%s\n' "$v_out" | sed -n 's/^v://p')")
	if [ -z "$remote_version" ]; then
		echo "cannot run $path on the target (e.g. a noexec mount or an execution policy)" >&2
		keep=yes
		[ "$status" != deployed ] || keep=no
		if [ "$keep" = no ] || [ "$ad_new" = yes ]; then
			remote "$(linux_remove_cmd "$path" "$dir_existed" "$keep" "$ad_new")" </dev/null >/dev/null 2>&1 || true
			[ "$status" != deployed ] || echo "removed $path again" >&2
		fi
		return 1
	fi
	# The version is the one the binary on the target reports, not the one of bin/VERSION.
	if [ "$remote_version" != "$version" ]; then
		echo "version differs: bin/VERSION is $version, the binary on the target reports $remote_version" >&2
	fi
	if [ "$ad_there" = yes ]; then
		apath=$(prep_field apath "$v_out")
		err=$(prep_field preload "$v_out")
		if [ -n "$err" ]; then
			echo "dns adapter unavailable: the target cannot preload it ($err)"
		else
			echo "dns adapter $ad_status: $apath"
		fi
	elif [ -n "$ad_msg" ]; then
		echo "$ad_msg"
	fi
	echo "$status: $path (version $remote_version, sha256 $local_sum)"
}

# linux_send BIN AD runs one transfer call and sets t_out to its output.
linux_send() {
	_cmd=$(linux_transfer_cmd "$1" "$2")
	t_out=$({
		if [ "$1" = yes ]; then cat "$file"; fi
		if [ "$2" = yes ]; then cat "$lib"; fi
	} | "$dir/remote.sh" "$route" "$_cmd" || true)
}

deploy_linux() {
	size=$(wc -c <"$file" | tr -d ' ')
	size_kib=$(((size + 1023) / 1024))
	lib=$bin/libbackscratcher_dns-$type.so
	have_lib=no lib_sum='' lib_size=0 lib_kib=0
	if [ -f "$lib" ]; then
		have_lib=yes
		lib_sum=$(sha256_of "$lib")
		lib_size=$(wc -c <"$lib" | tr -d ' ')
		lib_kib=$(((lib_size + 1023) / 1024))
	fi
	# The adapter targets glibc only; musl's loader would load it without complaint, so check for glibc's loader.
	case $type in
	linux-amd64) loader=/lib64/ld-linux-x86-64.so.2 ;;
	linux-arm64) loader=/lib/ld-linux-aarch64.so.1 ;;
	esac
	if [ $# -eq 1 ]; then
		if ! safe_path linux "$1"; then
			echo "skipped $1: the path may contain only letters, digits and $(path_chars linux), and must not start with -" >&2
			return 1
		fi
		words=$1
	elif [ "$persistent" = 1 ]; then
		words=.local/bin/backscratcher
	else
		# shellcheck disable=SC2016 # uid is a variable of the command for the target
		words='/tmp/backscratcher-$uid/backscratcher .local/bin/backscratcher'
	fi
	prep=$(remote "$(linux_prepare_cmd "$words" "$loader")" </dev/null 2>&1 || true)
	candidates=$(printf '%s\n' "$prep" | sed -n 's/^path=//p')
	if [ -z "$candidates" ]; then
		echo "could not run a command on the target of $route: $(printf '%s' "$prep" | tail -n 1)" >&2
		return 1
	fi
	glibc=$(prep_field glibc "$prep")
	headc=$(prep_field headc "$prep")
	if [ $# -eq 0 ] && [ "$persistent" != 1 ] && printf '%s\n' "$prep" | grep -q '^nouid$'; then
		echo "could not determine the user ID on the target" >&2
		return 1
	fi
	for p in $candidates; do
		if ! safe_path linux "$p"; then
			echo "skipped $p: the path may contain only letters, digits and $(path_chars linux), and must not start with -" >&2
			continue
		fi
		if linux_try "$p"; then
			return 0
		fi
	done
	return 1
}

# ---- Windows --------------------------------------------------------------------------------------------

# Prints "dir-exists" if the parent directory exists, followed by the file's SHA-256 hash if present.
# shellcheck disable=SC2016
query_cmd() {
	ps_encode "$(printf '$p = '"'%s'"'; if (Test-Path -LiteralPath (Split-Path $p) -PathType Container) { "dir-exists" }; if (Test-Path -LiteralPath $p) { (Get-FileHash -LiteralPath $p).Hash }' "$1")"
}
# Reads standard input into $o (a FileStream) in Windows PowerShell 5.1. Win32-OpenSSH hands the command an
# overlapped (asynchronous) pipe, and synchronous reads such as [Console]::OpenStandardInput() stop after
# about 128 KiB on it; the handle is therefore reopened as an asynchronous FileStream. FileStream rejects a
# synchronous handle (for example a pipe from cmd), and the console stream reads that one correctly.
# The single-quoted text is a command for the target: $ must reach the target unexpanded.
# shellcheck disable=SC2016
recv_ps='$s=[Console]::OpenStandardInput(); $h=$s.GetType().GetField('"'_handle'"', [Reflection.BindingFlags]'"'NonPublic,Instance'"').GetValue($s); try { $i=New-Object IO.FileStream($h, [IO.FileAccess]::Read, 65536, $true) } catch { $i=$s }; try { $i.CopyTo($o) } finally { $o.Close() }'
# Writes to a temporary .new file. The expected SHA-256 hash ($src_sum) is checked on the .new file before the
# rename: a transfer that was cut off must not replace a working binary, and a file that fails the check is
# removed. It fails before writing when the free space is below the size of the file ($size bytes), so the
# next default path is tried instead.
# The single-quoted text is a command for the target: $ must reach the target unexpanded.
# shellcheck disable=SC2016
upload_cmd() {
	ps_encode "$(printf '%s\n' \
		'$ErrorActionPreference = "Stop"' \
		"\$p = '$1'" \
		'New-Item -ItemType Directory -Force (Split-Path $p) | Out-Null' \
		'$f = $null; try { $f = (New-Object IO.DriveInfo ([IO.Path]::GetPathRoot($p))).AvailableFreeSpace } catch {}' \
		"if (\$f -ne \$null -and \$f -lt $size) { [Console]::Error.WriteLine('not enough disk space: $size_kib KiB needed, ' + [int64](\$f / 1KB) + ' KiB available'); exit 1 }" \
		'"writing"' \
		'$o = [IO.File]::Create($p + ".new")' \
		"$recv_ps" \
		'$h = (Get-FileHash -LiteralPath ($p + ".new")).Hash' \
		"if (\$h -ne '$src_sum') { [IO.File]::Delete(\$p + '.new'); Write-Output ('SHA-256 mismatch, the file was not replaced: ' + \$h); exit 1 }" \
		'if ([IO.File]::Exists($p)) { [IO.File]::Replace($p + ".new", $p, $null) } else { [IO.File]::Move($p + ".new", $p) }' \
		'(Get-FileHash -LiteralPath $p).Hash')"
}
# Removes the binary (and its parent directory if created by this run and empty). With "new" as the third
# argument only the temporary .new file is removed, so that a binary installed earlier stays.
# The single-quoted text is a command for the target: $ must reach the target unexpanded.
# shellcheck disable=SC2016
remove_cmd() {
	ps_encode "$(printf '$p = '"'%s'"'; foreach ($f in @(%s ($p + ".new"))) { try { [IO.File]::Delete($f) } catch {} }; $d = Split-Path $p; if (%s -and [IO.Directory]::Exists($d) -and -not [IO.Directory]::EnumerateFileSystemEntries($d).GetEnumerator().MoveNext()) { [IO.Directory]::Delete($d) }' "$1" "$([ "${3:-}" = new ] || echo '$p,')" "$([ "$2" = yes ] && echo '$false' || echo '$true')")"
}

# try_windows uploads the binary to $1 (if needed) and verifies execution.
try_windows() {
	path=$1
	if ! safe_path windows "$path"; then
		echo "skipped $path: the path may contain only letters, digits and $(path_chars windows), and must not start with -" >&2
		return 1
	fi
	src_sum=$local_sum
	size=$(wc -c <"$file" | tr -d ' ')
	size_kib=$(((size + 1023) / 1024))
	out=$(remote "$(query_cmd "$path")" </dev/null 2>&1 || true)
	dir_existed=no
	case $out in *dir-exists*) dir_existed=yes ;; esac
	remote_sum=$(printf '%s\n' "$out" | hash_of || true)
	if [ "$remote_sum" = "$src_sum" ]; then
		status="up to date"
	else
		status=deployed
		echo "sending backscratcher $version ($type) to $path ..." >&2
		out=$(remote "$(upload_cmd "$path")" <"$file" || true)
		remote_sum=$(printf '%s\n' "$out" | hash_of || true)
		if [ "$remote_sum" != "$src_sum" ]; then
			echo "could not install at $path (SHA-256 local $src_sum, remote ${remote_sum:-unknown})" >&2
			# Remove the partial file only if upload started. A binary that was installed before stays: only the
			# .new file is removed.
			case $out in *writing*) remote "$(remove_cmd "$path" "$dir_existed" new)" </dev/null >/dev/null 2>&1 || true ;; esac
			return 1
		fi
	fi
	run_out=$(remote "$(ps_encode "& '$path' --version")" </dev/null 2>&1 || true)
	remote_version=$(version_of "$run_out")
	if [ -z "$remote_version" ]; then
		echo "cannot run $path on the target (e.g. a noexec mount or an execution policy)" >&2
		if [ "$status" = deployed ]; then
			remote "$(remove_cmd "$path" "$dir_existed")" </dev/null >/dev/null 2>&1 || true
			echo "removed $path again" >&2
		fi
		return 1
	fi
	# The version is the one the binary on the target reports, not the one of bin/VERSION.
	if [ "$remote_version" != "$version" ]; then
		echo "version differs: bin/VERSION is $version, the binary on the target reports $remote_version" >&2
	fi
	echo "$status: $path (version $remote_version, sha256 $local_sum)"
}

if [ $# -eq 3 ]; then
	case $os in
	linux) deploy_linux "$3" ;;
	windows) try_windows "$3" ;;
	esac
	exit
fi

if [ "$os" = linux ]; then
	deploy_linux && exit 0
else
	select_paths "$route" "$os" "$persistent" || exit 1
	for p in $paths; do
		if try_windows "$p"; then
			exit 0
		fi
	done
fi
echo "no default location worked; give REMOTE_PATH explicitly (ask the user for a location they own)" >&2
exit 1
