#!/bin/sh
# Shared helper for detect.sh and deploy.sh; sourced, not run.
#
# ps_encode SCRIPT prints a one-line command that runs the PowerShell SCRIPT on a Windows target:
#   powershell -NoProfile -NonInteractive -EncodedCommand <BASE64>
# <BASE64> is the script in UTF-16LE, Base64-encoded. The line contains no quotes, % or $, so it means the
# same whether the default shell of sshd is cmd or PowerShell, and every hop of remote.sh passes it as is.
# Values placed in SCRIPT must be checked beforehand (deploy.sh accepts only safe path characters, hashes
# and numbers), and are put in single quotes inside the script.
ps_encode() {
	# Progress records would reach standard error as CLIXML when the output is redirected.
	# Windows PowerShell 5.1 writes standard output in the console code page, so set it to UTF-8.
	# shellcheck disable=SC2016 # PowerShell variable
	b64=$(printf '%s\n%s\n%s' \
		'$ProgressPreference = "SilentlyContinue"' \
		'[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)' \
		"$1" | iconv -f UTF-8 -t UTF-16LE | base64 | tr -d '\n\r')
	[ -n "$b64" ] || {
		echo "ps_encode: iconv or base64 failed" >&2
		return 1
	}
	printf 'powershell -NoProfile -NonInteractive -EncodedCommand %s' "$b64"
}
