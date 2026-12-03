#!/bin/sh
# Builds the hosted core for Linux and installs it on the GoDaddy cPanel account over SFTP.
#   deploy/godaddy/deploy.sh            (from plugins/anytime-fitness/core; needs Go and the deploy key)
# Server layout (in the cPanel account's home):
#   mcp-core/                  document root of mcp.technikolormedia.com: core.cgi, .htaccess, technikolor-core.env
#   technikolor-core-data/     club accounts and data (outside the web root, mode 700)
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
go vet ./... && go test ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o "$tmp/core.cgi" ./cmd/technikolor-core-server
printf 'DATA_DIR=%s/technikolor-core-data\nPUBLIC_URL=https://mcp.technikolormedia.com\n' "${TK_HOME:?set TK_HOME}" > "$tmp/technikolor-core.env"
sftp -b - -i "$KEY" -o IdentitiesOnly=yes "$HOST" <<SFTP
-mkdir technikolor-core-data
chmod 700 technikolor-core-data
put $tmp/core.cgi mcp-core/core.cgi.new
chmod 755 mcp-core/core.cgi.new
-rm mcp-core/core.cgi.old
-rename mcp-core/core.cgi mcp-core/core.cgi.old
rename mcp-core/core.cgi.new mcp-core/core.cgi
-rm mcp-core/core.cgi.old
put $tmp/technikolor-core.env mcp-core/technikolor-core.env
chmod 600 mcp-core/technikolor-core.env
put deploy/godaddy/htaccess mcp-core/.htaccess
chmod 644 mcp-core/.htaccess
SFTP
curl -fsS https://mcp.technikolormedia.com/healthz
