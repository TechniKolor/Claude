# Technikolor Media — Claude plugins

Claude plugins from [Technikolor Media](https://www.technikolormedia.com) for Anytime Fitness franchisees in Canada.

## Anytime Fitness marketing team (`anytime-fitness`) — early preview

AI agents that run a club's local marketing from Claude, working in the owner's own signed-in Chrome:

- **Meta Ads agent**: performance checks, budget changes, copy edits and new campaigns with Anytime Fitness defaults.
- **Google Ads agent**: performance checks, search terms and negative keywords, budget changes, responsive search ads, pausing, bid strategies and new campaigns.
- **YouTube agent**: channel checks, uploads (always Private first), titles and descriptions, publishing and scheduling, comment replies.
- **Google Business Profile, Club OS and Digital Stack agents** (read-only for now): reviews and listing health, leads and tours, franchise campaigns and creatives. They report and draft; the owner posts and sends.
- **Technikolor core**: an MCP server that enforces the club's rules in code. It applies monthly budget caps, daily change limits, banned wording and offer disclaimers. Nothing goes live without the owner's approval, unless the owner has turned on autopilot for that kind of change within set limits. Every action is logged.
- **Commands**: `/club-setup`, `/agent-folders`, `/club-briefing`, `/weekly-report`.

`/agent-folders` gives each agent its own project folder in `~/Documents/Technikolor-AF/Agents/` (AF Meta Ads, AF Google Ads, AF YouTube, AF Google Business Profile, AF Club OS, AF Digital Stack). Every session opened in a folder runs as that agent, so the six show up by name on the left side of Claude.

More to come: the read-only agents taking actions with approval, national campaign roll-out, organic social and the daily optimizer.

### Install (Claude desktop app, Code tab)

```
/plugin marketplace add TechniKolor/Claude
/plugin install anytime-fitness@technikolor-media
```

Then start a new session and run `/club-setup`. You need Claude in Chrome connected, and you sign in to each service yourself. The agents never handle passwords or two-factor codes.

Nothing else to install: the core ships as a small self-contained program for macOS 13 or later (Apple silicon and Intel) and Windows 10 or later. You don't need Python or Node.

**Updating from 0.2.x:** run `/plugin marketplace update technikolor-media`, then `/plugin uninstall anytime-fitness@technikolor-media` and `/plugin install anytime-fitness@technikolor-media`, and start a new session. Club profiles, approvals and logs in `~/.technikolor-af/` carry over as they are.

To check the core is running, type `/mcp` in a session: `plugin:anytime-fitness:technikolor-core` should show as connected.

### Development

The core is written in Go using only the standard library (`plugins/anytime-fitness/core`):

- `af/`: the engine (club profiles, rules, approvals, autopilot, action log). It has no transport code, so a hosted server can reuse it.
- `mcp/`: the MCP JSON-RPC handler and stdio loop.
- `cmd/technikolor-core/`: the program the plugin runs.
- `bin/`: the built binaries that ship in the plugin. `.mcp.json` picks `bin/${OS:-darwin}/`. Windows sets `OS=Windows_NT`; macOS leaves `OS` unset.

Build and test (needs [Go](https://go.dev/dl)): `plugins/anytime-fitness/core/build.sh` runs `go vet` and `go test`, then rebuilds every binary in `bin/`. Commit the rebuilt binaries with the code change.

Smoke test the shipped binary over stdio: `python3 -I plugins/anytime-fitness/core/test_server.py` (optional; you can also pass another server command).

Push with `git`, not GitHub's web upload. The web upload drops the executable bit on `bin/darwin/technikolor-core`, and macOS then won't start the core.

### Changes

- **0.4.0**: Google Ads and YouTube agents; read-only Google Business Profile, Club OS and Digital Stack agents; `/agent-folders` (one project folder per agent); `club_list`; Google and YouTube task types; look-only dry runs on Google Ads, YouTube, Business Profile and Club OS; Google, YouTube and Business Profile character limits in `check_copy` and `propose_action`; agents check they're in the club's Chrome profile.
- **0.3.0**: The core is now a self-contained program, so the plugin no longer needs Python. Every tool behaves the same as in 0.2.0, and existing club data carries over.
- **0.2.0**: Meta dry run is look-only; budget-change steps (`plan_budget_steps`); `pace_check` against intended campaign budgets, the cap at Meta's max daily spend, and alert thresholds; one task-type list (`task_types`); screenshots kept in the club's evidence folder; warnings for unpublished edits; Essential enhancements and multi-advertiser defaults; copy follows the club's language.
- **0.1.0**: First preview.

Not affiliated with or endorsed by Anytime Fitness, LLC.
