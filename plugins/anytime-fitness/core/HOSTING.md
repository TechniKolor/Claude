# Hosted Technikolor core

`cmd/technikolor-core-server` serves the same engine (`af/`) and MCP handler (`mcp/`) as the
`technikolor-core` program in the GitHub edition, as a remote MCP server for the directory
edition of the plugin (`directory-edition/` at the repo root).

- **Transport:** MCP streamable HTTP at `POST /mcp`, JSON replies (the core never starts messages, so no SSE stream). JSON-RPC batches accepted for older clients.
- **Sign-in:** OAuth 2.1 as the MCP authorization spec expects: protected-resource and authorization-server metadata under `/.well-known/`, dynamic client registration (`/register`), authorization code with PKCE S256 (`/authorize`, `/token`), one-hour access tokens and rotating 60-day refresh tokens. The sign-in page asks for the club account's **access code**, which the owner types themselves; agents never see it. For Claude Code users the access code also works directly as `Authorization: Bearer <code>`.
- **Isolation:** every request is bound to one account and gets an engine rooted at `accounts/<id>/clubs` and `accounts/<id>/brand`. `club_id` is checked against `^[a-z0-9][a-z0-9-]{1,40}$`, so no path leaves the account's folder. Each account's calls run one at a time.
- **Hosted differences:** `brand_get` returns the guide's text (no server paths); `brand_install` (hosted only) stores the pack's two small files; `record_result` records `evidence_files` paths without reading them (screenshots stay on the owner's computer); `club_get` has no `evidence_dir`.
- **Stored on the server:** `accounts.json` (ID, name, SHA-256 of the access code), `oauth.json` (clients, SHA-256 of tokens), and per account the club profile, brief, approvals, autopilot rules, action log and brand rules. No passwords, member records or screenshots. Logs carry the account and tool name only.

## Run it locally

```sh
cd plugins/anytime-fitness/core
go test ./...
go build -o /tmp/tkcore ./cmd/technikolor-core-server
DATA_DIR=/tmp/tkdata /tmp/tkcore account add af-test "AF Test Club"     # prints the access code once
DATA_DIR=/tmp/tkdata PUBLIC_URL=http://localhost:8787 PORT=8787 /tmp/tkcore serve
```

## Where it runs: GoDaddy cPanel (live)

`https://mcp.technikolormedia.com` is a subdomain on Technikolor Media's GoDaddy cPanel hosting (server in Phoenix, US). Shared hosting can't keep a program running, so Apache runs `core.cgi` once per request (CGI). The core supports that: OAuth state lives in `oauth.json` under a file lock and each account's tool calls take a file lock, so concurrent requests are safe. In CGI mode the program reads the whole request and sends the reply with a Content-Length (otherwise Apache can cut replies short).

| Path on the server | What |
|---|---|
| `~/mcp-core/` | document root of the subdomain: `core.cgi`, `.htaccess` (from `deploy/godaddy/htaccess`), `technikolor-core.env` (blocked from the web) |
| `~/technikolor-core-data/` | accounts, OAuth state and club data, outside the web root, mode 700 |

DNS: an A record `mcp` → 107.180.28.183 in GoDaddy DNS. HTTPS: cPanel AutoSSL (Let's Encrypt), renewed automatically.

Access: SFTP with the deploy key `~/.ssh/technikolor_godaddy` (authorized in cPanel → SSH Access → Manage SSH Keys as `technikolor_godaddy`). The account has no shell, so club accounts are managed by downloading `accounts.json`, changing it here and uploading it back:

```sh
cd plugins/anytime-fitness/core
deploy/godaddy/deploy.sh                                         # build, test, upload, health check
deploy/godaddy/account.sh add af-the-grand "AF The Grand (Surrey BC)"   # prints the access code once
deploy/godaddy/account.sh list
deploy/godaddy/account.sh rotate af-the-grand                    # new code; signs out every connection
deploy/godaddy/account.sh disable af-the-grand
```

To import a club from a GitHub install, run `account import` against a local copy of the data folder (download `technikolor-core-data/` with SFTP, import, upload the account's folder back).

Notes: the cPanel account is close to its 250,000-file limit; the core adds fewer than ten files plus a few per club. The core shares the server with the WordPress sites on that account.

## Other hosting options (approximate monthly cost, USD)

| Option | Cost | Notes |
|---|---|---|
| Fly.io, Toronto | about $2–5 | One small machine (shared-cpu-1x, 256 MB) plus a 1 GB encrypted volume ($0.15) with daily snapshots. Data stays in Canada. `fly.toml` and `Dockerfile` are here. Card on file needed. |
| DigitalOcean droplet, Toronto | $6 + backups $1.20 | Plain Linux VM; you run Caddy for HTTPS and keep the OS patched. |
| Google Cloud Run, Montréal | about $0–2 | Free tier covers the traffic, but the disk is temporary: club data would need a Cloud Storage volume, which handles the core's file writes less safely. Needs max-instances=1. |
| Render / Railway | $7–10 incl. disk | Simple, but no Canadian region. |

## Deploy on Fly.io

Needs the user's OK first: it creates a paid account and a public server.

```sh
brew install flyctl                    # or: curl -L https://fly.io/install.sh | sh
fly auth signup                        # or fly auth login; adds a card
cd plugins/anytime-fitness/core
fly launch --no-deploy --copy-config --name technikolor-core --region yyz
fly volumes create core_data --region yyz --size 1 --encrypted
fly deploy
fly certs add mcp.technikolormedia.com # then add the CNAME it shows: mcp -> technikolor-core.fly.dev
curl https://mcp.technikolormedia.com/healthz
```

Until the domain is set up, set `PUBLIC_URL` in `fly.toml` to `https://technikolor-core.fly.dev` and build the directory edition with `--url https://technikolor-core.fly.dev/mcp`. `PUBLIC_URL` must be the address clients reach, because the OAuth metadata is built from it.

## Club accounts

Run on the server (`fly ssh console -C "<command>"`):

```sh
/technikolor-core-server account add af-the-grand "AF The Grand (Surrey BC)"   # prints the access code once
/technikolor-core-server account list
/technikolor-core-server account rotate af-the-grand    # new code; signs out every connection
/technikolor-core-server account disable af-the-grand   # block and sign out
/technikolor-core-server account import af-the-grand /data/import/<club_id>   # bring over a GitHub-install club folder
```

Send the access code to the owner privately (not by the same channel as the plugin link). For an import, copy the club's folder from the owner's `~/.technikolor-af/<club_id>/` to the server first (`fly ssh sftp shell`, then `put`), import it, and delete the copy. Evidence screenshots are not imported; they stay on the owner's computer.
