# Technikolor Media — Claude plugins

Claude plugins from [Technikolor Media](https://www.technikolormedia.com) for Anytime Fitness franchisees in Canada.

## Anytime Fitness marketing team (`anytime-fitness`) — early preview

AI agents that run a club's local marketing from Claude, working in the owner's own signed-in Chrome:

- **Meta Ads agent**: performance checks, budget changes, copy edits and new campaigns with Anytime Fitness defaults.
- **Technikolor core**: an MCP server that enforces the club's rules in code. It applies monthly budget caps, daily change limits, banned wording and offer disclaimers. Nothing goes live without the owner's approval, unless the owner has turned on autopilot for that kind of change within set limits. Every action is logged.
- **Commands**: `/club-setup`, `/club-briefing`, `/weekly-report`.

More agents are coming: Google Ads, Business Profile, national campaign roll-out, social & YouTube, Club OS and the daily optimizer.

### Install (Claude desktop app, Code tab)

```
/plugin marketplace add TechniKolor/Claude
/plugin install anytime-fitness@technikolor-media
```

Then start a new session and run `/club-setup`. You need Claude in Chrome connected, and you sign in to each service yourself. The agents never handle passwords or two-factor codes.

Requires Python 3 for now (preview).

### Development

Core tests: `python3 -I plugins/anytime-fitness/core/test_server.py`

### Changes

- **0.2.0**: Meta dry run is look-only; budget-change steps (`plan_budget_steps`); `pace_check` against intended campaign budgets, the cap at Meta's max daily spend, and alert thresholds; one task-type list (`task_types`); screenshots kept in the club's evidence folder; warnings for unpublished edits; Essential enhancements and multi-advertiser defaults; copy follows the club's language.
- **0.1.0**: First preview.

Not affiliated with or endorsed by Anytime Fitness, LLC.
