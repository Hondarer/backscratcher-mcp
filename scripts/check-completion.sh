#!/usr/bin/env bash
# Loads the shell completions of backscratcher (bash, and zsh and fish when they are installed)
# and checks their candidates.
# usage: check-completion.sh BACKSCRATCHER
# Prints one "ok   completion ..." line per check. Exits with 1 when a check fails. A missing bash
# is an error; a missing zsh or fish is reported as "skip" (these shells are optional).
# BACKSCRATCHER_COMPLETION_REQUIRE (comma-separated shells, e.g. bash,zsh,fish) turns a missing listed
# shell into a failure; CI sets it per OS so that a check is never skipped silently.
set -u

if [ $# -ne 1 ] || [ ! -x "$1" ]; then
    echo "usage: $0 BACKSCRATCHER" >&2
    exit 2
fi
if [ -z "${BASH_VERSION:-}" ]; then
    echo "FAIL completion bash: this script needs bash" >&2
    exit 1
fi

work=$(mktemp -d "${TMPDIR:-/tmp}/bsc.XXXXXX")
trap 'rm -rf "$work"' EXIT
mkdir "$work/bin"
# Keep the .exe suffix on Windows (Git Bash).
case $1 in
    *.exe) cp "$1" "$work/bin/backscratcher.exe" ;;
    *) cp "$1" "$work/bin/backscratcher" ;;
esac
# No session runs there, so the tools come from the built-in list.
mkdir -m 700 "$work/s"
export PATH="$work/bin:$PATH"
export BACKSCRATCHER_SESSION_DIR="$work/s"
export BACKSCRATCHER_SESSION=

failed=0
require=",$(printf '%s' "${BACKSCRATCHER_COMPLETION_REQUIRE:-}" | tr -d ' '),"

# missing SHELL: reports a shell that is not installed; a failure when the shell is required.
missing() {
    case $require in
        *",$1,"*)
            echo "FAIL completion $1: $1 is not installed but is listed in BACKSCRATCHER_COMPLETION_REQUIRE"
            failed=$((failed + 1))
            ;;
        *) echo "skip completion $1: $1 is not installed" ;;
    esac
}

# check SHELL LINE EXPECTED GOT: compares the candidates (space-separated).
check() {
    if [ "$4" = "$3" ]; then
        echo "ok   completion $1: '$2' -> $4"
    else
        echo "FAIL completion $1: '$2' -> '$4', expected '$3'"
        failed=$((failed + 1))
    fi
}

# Each case is "LINE|EXPECTED".
cases=(
    'backscratcher se|session'
    'backscratcher session st|start status stop'
    'backscratcher session start --det|--detach'
    'backscratcher call fs_re|fs_read fs_remove'
    'backscratcher call fs_read pa|path='
    'backscratcher call fs_read --pr|--pretty'
    'backscratcher tools sys_get_i|sys_get_info'
)

# bash: load the script and call the completion function with the variables bash sets.
echo "bash $BASH_VERSION"
# eval instead of "source <(...)": process substitution with source is unreliable in bash 3.2.
# The completion function must work in shells without "set -u" (the default for users), and bash 3.2
# treats an empty array as unset under it, so "set -u" is off while the function runs.
eval "$(backscratcher completion bash)"
if complete -p backscratcher 2>/dev/null | grep -q _backscratcher_complete; then
    echo "ok   completion bash: loaded (complete -p backscratcher)"
else
    echo "FAIL completion bash: the script did not register a completion for backscratcher"
    failed=$((failed + 1))
fi
for c in "${cases[@]}"; do
    line=${c%%|*}
    COMP_LINE=$line
    COMP_POINT=${#line}
    COMPREPLY=()
    set +u
    _backscratcher_complete
    got=${COMPREPLY[*]}
    set -u
    check bash "$line" "${c#*|}" "$got"
done

# zsh: load the script after compinit; compadd and _files are replaced by functions that print
# what the completion function passes to them.
if command -v zsh >/dev/null 2>&1; then
    zsh --version
    for c in "${cases[@]}"; do
        line=${c%%|*}
        got=$(zsh -f -c '
            autoload -Uz compinit && compinit -u -d "$1/zcompdump"
            source <(backscratcher completion zsh)
            compadd() { [[ $1 == -S ]] && shift 2; shift; print -r -- "$@" }
            _files() { print FILES }
            words=(${(z)2})
            [[ $2 == *" " ]] && words+=("")
            CURRENT=${#words}
            _backscratcher
        ' zsh "$work" "$line")
        check zsh "$line" "${c#*|}" "$got"
    done
else
    missing zsh
fi

# fish: complete -C prints the candidates of a command line, each with an optional description.
if command -v fish >/dev/null 2>&1; then
    fish --version
    for c in "${cases[@]}"; do
        line=${c%%|*}
        # shellcheck disable=SC2016 # fish expands $argv[1], not bash
        got=$(fish --no-config -c 'backscratcher completion fish | source; complete -C $argv[1]' "$line" | cut -f1 | tr '\n' ' ')
        check fish "$line" "${c#*|}" "${got% }"
    done
else
    missing fish
fi

[ "$failed" -eq 0 ]
