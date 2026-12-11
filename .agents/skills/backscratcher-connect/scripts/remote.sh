#!/bin/sh
# Executes a command on the target over nested `ssh -T` hops, shell-quoting it for each jump host.
# The last element of the route may instead be a container, entered with `exec -i` of its runtime.
#
# Usage: remote.sh ROUTE COMMAND
#   ROUTE   comma-separated hop list from nearest jump host to target (e.g. hop1,target).
#           No element may start with - (it would reach ssh as an option); hop names are quoted for
#           the shell of each jump host.
#           The last element may be podman:CONTAINER, docker:CONTAINER or kubectl:POD
#           (e.g. podman:web, or hop1,podman:web to enter a container on hop1).
#   COMMAND command line passed to the target host's login shell, or to `sh -c` in a container
# Forwards standard input to the remote command.
# A later hop name and the command that a jump host runs are passed to its shell unquoted when they are
# made only of letters, digits, _@%+=:,./- and spaces, which every login shell of a jump host (cmd,
# PowerShell or a POSIX shell) leaves unchanged. Other text is single-quoted, which only a POSIX shell
# on the jump host reads correctly. BACKSCRATCHER_SSH_OPTS reaches each jump host's shell as it is.
#
# Environment:
#   BACKSCRATCHER_SSH_OPTS      SSH options applied at each hop (default: -o BatchMode=yes)
#   BACKSCRATCHER_SSH           command for the first hop's ssh instead of `ssh`; set it to
#                            "/path/to/backscratcher ssh" to use passwords stored with backscratcher ssh-pass
#                            (the first hop then also gets -o BatchMode=no, which takes precedence)
#   BACKSCRATCHER_PODMAN_OPTS   extra options for `podman exec` (e.g. --user dev)
#   BACKSCRATCHER_DOCKER_OPTS   extra options for `docker exec` (e.g. --user dev)
#   BACKSCRATCHER_KUBECTL_OPTS  extra options for `kubectl exec` (e.g. -n app -c web)
set -eu

if [ $# -ne 2 ]; then
	echo "usage: $0 HOST[,HOST...][,podman:NAME|docker:NAME|kubectl:POD] COMMAND" >&2
	exit 2
fi
route=$1
cmd=$2
opts=${BACKSCRATCHER_SSH_OPTS:--o BatchMode=yes}

# shellcheck source=lib/posix.sh
. "$(cd "$(dirname "$0")" && pwd)/lib/posix.sh"
# q single-quotes its argument for safe evaluation by a POSIX shell.
q() { sh_quote "$1"; }

# The route is split into hops on purpose; hop names contain no spaces. Pathname expansion is off
# so that a hop name with glob characters is not replaced by local file names.
set -f
# shellcheck disable=SC2046
set -- $(printf '%s' "$route" | tr ',' ' ')
set +f
if [ $# -eq 0 ]; then
	echo "remote.sh: empty route" >&2
	exit 2
fi

# A container element turns the command into an `exec -i` of its runtime; never use -t, which
# would put a terminal between backscratcher's JSON-RPC stream and the client.
# An element that starts with - would reach ssh (or the container runtime) as an option such as
# -oProxyCommand=..., which runs a command here or on a jump host.
for e; do
	case $e in
	podman:* | docker:* | kubectl:*) n=${e#*:} ;;
	*) n=$e ;;
	esac
	case $n in
	-*)
		echo "remote.sh: route element must not start with -: $e" >&2
		exit 2
		;;
	esac
done

for last; do :; done
hops=$#
s=$cmd
case $last in
podman:* | docker:* | kubectl:*)
	runtime=${last%%:*}
	name=${last#*:}
	if [ -z "$name" ]; then
		echo "remote.sh: empty name in route element $last" >&2
		exit 2
	fi
	case $runtime in
	podman) s="podman exec -i ${BACKSCRATCHER_PODMAN_OPTS:-} $(q "$name") sh -c $(q "$cmd")" ;;
	docker) s="docker exec -i ${BACKSCRATCHER_DOCKER_OPTS:-} $(q "$name") sh -c $(q "$cmd")" ;;
	kubectl) s="kubectl exec -i ${BACKSCRATCHER_KUBECTL_OPTS:-} $(q "$name") -- sh -c $(q "$cmd")" ;;
	esac
	hops=$(($# - 1))
	;;
esac
i=0
for h; do
	i=$((i + 1))
	[ "$i" -le "$hops" ] || break
	case $h in
	podman:* | docker:* | kubectl:*)
		echo "remote.sh: a container element must be the last element of the route: $h" >&2
		exit 2
		;;
	esac
done
if [ "$hops" -eq 0 ]; then
	# The container runs on this machine.
	eval "exec $s"
fi

# Wrap the command in nested ssh invocations from the target host outward to the first hop.
i=$hops
while [ "$i" -gt 1 ]; do
	eval "h=\${$i}"
	# The hop name is quoted too: the shell of the previous hop evaluates this text.
	s="ssh -T $opts $(hop_quote "$h") $(hop_quote "$s")"
	i=$((i - 1))
done
# The first hop runs on this machine: with BACKSCRATCHER_SSH (the backscratcher ssh wrapper) it may answer
# password prompts from passwords stored with backscratcher ssh-pass, and never waits for a terminal.
# ssh uses the first value given for an option, so BatchMode=no wins over BatchMode=yes in $opts.
first=ssh
first_opts=
if [ -n "${BACKSCRATCHER_SSH:-}" ]; then
	first=$BACKSCRATCHER_SSH
	first_opts="-o BatchMode=no"
fi
# $first and the option lists hold several words that must be split into arguments.
# shellcheck disable=SC2086
exec $first -T $first_opts $opts "$1" "$s"
