# Embedded in Ringo; the socket belongs to an agent private to this run.
set -eu
SSH_AUTH_SOCK=$1
export SSH_AUTH_SOCK
key=$2
shift 2
if ! ssh-add -l >/dev/null 2>&1; then
	ssh-add "$key"
fi
exec ssh "$@"
