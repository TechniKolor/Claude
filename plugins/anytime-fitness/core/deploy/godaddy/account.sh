#!/bin/sh
# Club accounts on the GoDaddy-hosted core (the account has SFTP but no shell):
# downloads accounts.json, runs the account command here, uploads it back.
#   deploy/godaddy/account.sh add af-the-grand "AF The Grand (Surrey BC)"
#   deploy/godaddy/account.sh list | rotate <id> | disable <id> | enable <id>
# The server only reads accounts.json, so this never races with it. Access codes are printed here once and never uploaded.
set -eu
cd "$(dirname "$0")/../.."
# Server login comes from ~/.config/technikolor-core/godaddy.env (kept off the repo):
#   TK_HOST=<cpanel user>@<server>   TK_HOME=/home/<cpanel user>   TK_KEY=~/.ssh/technikolor_godaddy
[ -f "$HOME/.config/technikolor-core/godaddy.env" ] && . "$HOME/.config/technikolor-core/godaddy.env"
: "${TK_HOST:?set TK_HOST in ~/.config/technikolor-core/godaddy.env}"
KEY=${TK_KEY:-$HOME/.ssh/technikolor_godaddy}
HOST=$TK_HOST
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/tk" ./cmd/technikolor-core-server
mkdir -p "$tmp/data"
sftp -q -b - -i "$KEY" -o IdentitiesOnly=yes "$HOST" <<SFTP >/dev/null
-get technikolor-core-data/accounts.json $tmp/data/accounts.json
SFTP
DATA_DIR="$tmp/data" "$tmp/tk" account "$@"
if [ "${1:-}" != "list" ]; then
  sftp -q -b - -i "$KEY" -o IdentitiesOnly=yes "$HOST" <<SFTP >/dev/null
put $tmp/data/accounts.json technikolor-core-data/accounts.json.new
chmod 600 technikolor-core-data/accounts.json.new
-rm technikolor-core-data/accounts.json.old
-rename technikolor-core-data/accounts.json technikolor-core-data/accounts.json.old
rename technikolor-core-data/accounts.json.new technikolor-core-data/accounts.json
-rm technikolor-core-data/accounts.json.old
SFTP
  echo "Uploaded accounts.json"
fi
