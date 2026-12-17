# Technikolormedia.com x Anytime Fitness CANADA

Claude plugins from [Technikolor Media](https://www.technikolormedia.com) for Anytime Fitness franchisees in Canada.

## Anytime Fitness marketing team (`technikolor`) — early preview

AI agents that run a club's local marketing from Claude, working in the owner's own signed-in Chrome:

Eight agents, one per system in the Anytime Fitness ecosystem. Corporate sets the campaign and the brand, and the agents localize it for the club, on brand:

- **Dashboard agent**: reads what corporate is running (campaign, updates, deadlines, resources and the SOM) and keeps a shared **campaign brief** every other agent builds from. Updates the club website and campaign landing pages, and handles management email, with the owner's yes.
- **Digital Stack agent**: finds the campaign's creatives, localizes them for the club and downloads them for every channel.
- **Club OS agent**: the CRM. Leads, tours, follow-ups, payment reminders, automated responses, and campaigns for personal training and promotions (checked against Canada's anti-spam law), plus one-to-one email from the club inbox.
- **Meta Ads agent**: performance checks, budget changes, copy edits and new campaigns with Anytime Fitness defaults.
- **Google Ads agent**: performance checks, search terms and negative keywords, budget changes, responsive search ads, pausing, bid strategies and new campaigns.
- **YouTube agent**: channel checks, uploads (always Private first), titles and descriptions, publishing and scheduling, comment replies.
- **Google Business Profile agent** (read-only): reviews and listing health; drafts replies from the brief.
- **Social agent**: a weekly feed plan built from AF Canada's monthly social media calendar, the campaign brief and localized creatives, with on-brand captions; publishes each approved post to Facebook and Instagram (Meta Business Suite), Google Business Profile and YouTube Shorts; boosts and comment replies with approval; audits and optimizes every profile.
- **Brand guide in every agent**: each club keeps a private brand pack (the AF brand guide and its rules) on its own computer, installed with `/brand-setup`. Every agent reads it before writing, and the core blocks off-brand copy (brand name, tagline, framework wording, never-use phrases, Instagram limits). The brand pack is never in this repository.
- **Technikolor core**: an MCP server that enforces the club's rules in code. It applies monthly budget caps, daily change limits, banned wording and offer disclaimers. Nothing goes live without the owner's approval, unless the owner has turned on autopilot for that kind of change within set limits. Every action is logged.
![Club performance dashboard](plugins/anytime-fitness/dashboard/dashboard-preview.png)

- **Club performance dashboard**: appears in the owner's Claude right after `/club-setup` (sample numbers until the first refresh). `/club-dashboard` builds a private page in the owner's Claude (styled like the Technikolor client portal and the AF brand guide) with new members from ads, the ad-to-member funnel, ads vs cap, missed payments (counts only), leads and tours, social, corporate and approvals, refreshed by the agents every morning.
- **Commands**: `/club-setup`, `/brand-setup`, `/agent-folders`, `/club-dashboard`, `/club-briefing`, `/weekly-report`, `/monthly-review`.

`/agent-folders` gives each agent its own project folder in `~/Documents/Technikolor-AF/Agents/` (AF Dashboard, AF Digital Stack, AF Club OS, AF Meta Ads, AF Google Ads, AF YouTube, AF Google Business Profile, AF Social). Every session opened in a folder runs as that agent, so the eight show up by name on the left side of Claude.

More to come: the daily optimizer.

### Install (Claude desktop app, Code tab)

```
/plugin marketplace add TechniKolor/Claude
/plugin install technikolor@technikolor-media
```

Then start a new session and run `/club-setup`, then `/brand-setup <link>` with the private Google Drive link Technikolor Media shares with your club. Only two small rule files are installed; the full brand guide PDF stays in that Drive folder and agents view it there. You need Claude in Chrome connected, and you sign in to each service yourself. The agents never handle passwords or two-factor codes.

Nothing else to install: the core ships as a small self-contained program for macOS 13 or later (Apple silicon and Intel) and Windows 10 or later. You don't need Python or Node.

**Updating from 0.6.5 or earlier:** the plugin is now called `technikolor` (it was `anytime-fitness`). Run `/plugin marketplace update technikolor-media`, then `/plugin uninstall anytime-fitness@technikolor-media` and `/plugin install technikolor@technikolor-media`, start a new session, and run `/agent-folders` again so the agent folders use the new name. Club profiles, approvals and logs in `~/.technikolor-af/` carry over as they are.

To check the core is running, type `/mcp` in a session: `plugin:technikolor:technikolor-core` should show as connected.

### Development

The core is written in Go using only the standard library (`plugins/anytime-fitness/core`):

- `af/`: the engine (club profiles, rules, approvals, autopilot, action log). It has no transport code, so a hosted server can reuse it.
- `mcp/`: the MCP JSON-RPC handler and stdio loop.
- `cmd/technikolor-core/`: the program the plugin runs.
- `hosted/` and `cmd/technikolor-core-server/`: the hosted core, a remote MCP server (streamable HTTP, OAuth, one sealed-off account per club) for the plugin directory edition. See `plugins/anytime-fitness/core/HOSTING.md`.
- `bin/`: the built binaries that ship in the plugin. `.mcp.json` picks `bin/${OS:-darwin}/`. Windows sets `OS=Windows_NT`; macOS leaves `OS` unset.

Build and test (needs [Go](https://go.dev/dl)): `plugins/anytime-fitness/core/build.sh` runs `go vet` and `go test`, then rebuilds every binary in `bin/`. Commit the rebuilt binaries with the code change.

Smoke test the shipped binary over stdio: `python3 -I plugins/anytime-fitness/core/test_server.py` (optional; you can also pass another server command).

Directory edition: Claude's plugin directory doesn't take programs or scripts from unverified organizations, so `directory-edition/build.py` builds `directory-edition/technikolor/` from this plugin with only the agents, skills and commands, and an `.mcp.json` that points at the hosted core. Edit the plugin here and rebuild; check with `claude plugin validate directory-edition/anytime-fitness --profile directory --strict`. Moving clubs over: `directory-edition/MIGRATING.md`.

Push with `git`, not GitHub's web upload. The web upload drops the executable bit on `bin/darwin/technikolor-core`, and macOS then won't start the core.

### Changes

- **0.9.0**: Version numbers line up: the GitHub edition moves to 0.9.0, ahead of the directory edition's 0.8.0, and both editions share one number from here on. The hub starts the eight agents when the owner says "set up my agents" in it (the app only allows that on the owner's own message); `/agent-folders` now pins the hub and tells the owner to do that.
- **0.6.8**: One pinned entry: `/agent-folders` starts **Anytime Fitness MCP · Club Performance** (new `club-performance` agent, opens on the dashboard) and nests the eight agents under it as a dropdown. Club OS becomes **Club OS & ABC**: ABC (new `abc-portal` skill) is the read-only record of members and missed payments, Club OS does the follow-ups, and the dashboard's members and billing come from ABC. New `/monthly-review` for monthly check-ins (multi-club summary). `/club-setup` asks for the ABC portal and club number and handles multi-club owners.
- **0.6.7**: The dashboard is visible from day one: `/agent-folders` adds an **AF Club Performance** folder on the left that opens the club's dashboard, every agent ends its reports with the dashboard link, and `/club-briefing` starts with it.

- **0.6.5**: The dashboard appears right after `/club-setup` (`/club-dashboard <club> preview`, sample numbers clearly marked until the first refresh); dashboard picture on the listing; the monthly goal is stored as `accounts.goal_new_members_from_ads`.
- **0.6.4**: Club performance dashboard (`/club-dashboard`, `club-dashboard` skill, `dashboard/` page): the agents read their numbers read-only into `data.json`, the page is created privately in the owner's Claude and refreshed by replacing only `data.json`, with an optional 7:00 a.m. daily refresh. Sections an agent couldn't read show "Not read yet".
- **0.6.3**: The Mac core ships as two smaller files (Apple silicon and Intel) with a tiny launcher that picks the right one, so every file is under the plugin directory's 5 MiB limit. Nothing changes for clubs.
- **0.6.2**: Public name "Technikolormedia.com x Anytime Fitness CANADA", built with the written approval of Anytime Fitness Canada.
- **0.6.1**: `/brand-setup` installs the brand pack from the club's private Google Drive folder (two small files; the PDF stays in Drive and agents view it there), plugin icon, license, and the sites the plugin works on declared for Claude's plugin directory.
- **0.6.0**: The Anytime Fitness brand guide in every agent and in the core: a private, per-club brand pack (`brand_get`, `/brand-setup`, `af-brand` skill), brand checks in `check_copy` and `propose_action`, and Instagram caption/bio limits. New Social agent (AF Social) with a weekly feed plan, approval-gated publishing to Facebook, Instagram, Google Business Profile and YouTube, boosts, comment replies and profile optimization (`social.post`, `social.boost`, `social.comment_reply`, `profile.update`). The Dashboard agent now records the monthly social media calendar in the brief.
- **0.5.0**: The AF ecosystem in every agent: a shared campaign brief (`brief_get`, `brief_update`) kept by the new Dashboard agent; an `af-ecosystem` skill; Digital Stack localizes and downloads creatives, and Club OS runs campaigns, payment reminders, automated responses and one-to-one email, each with the owner's yes; CASL checks on Club OS campaigns; `club_setup` merges accounts instead of replacing them.
- **0.4.0**: Google Ads and YouTube agents; read-only Google Business Profile, Club OS and Digital Stack agents; `/agent-folders` (one project folder per agent); `club_list`; Google and YouTube task types; look-only dry runs on Google Ads, YouTube, Business Profile and Club OS; Google, YouTube and Business Profile character limits in `check_copy` and `propose_action`; agents check they're in the club's Chrome profile.
- **0.3.0**: The core is now a self-contained program, so the plugin no longer needs Python. Every tool behaves the same as in 0.2.0, and existing club data carries over.
- **0.2.0**: Meta dry run is look-only; budget-change steps (`plan_budget_steps`); `pace_check` against intended campaign budgets, the cap at Meta's max daily spend, and alert thresholds; one task-type list (`task_types`); screenshots kept in the club's evidence folder; warnings for unpublished edits; Essential enhancements and multi-advertiser defaults; copy follows the club's language.
- **0.1.0**: First preview.

Built by Technikolor Media with the written approval of Anytime Fitness Canada. Anytime Fitness and related marks belong to their owners.
