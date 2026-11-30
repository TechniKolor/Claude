---
description: Morning briefing for your club — what the agents see, what they recommend, and what needs your yes.
argument-hint: "[club-id]"
---
Run a briefing for club `$ARGUMENTS` (if empty, use the only club profile, or ask).

1. `club_get`, `autopilot_status`, and `list_actions` with status `pending_approval`.
2. Use the `meta-ads` agent to read Meta performance (last 7 days and month to date) — read-only.
3. Summarize in under 15 lines: spend vs cap pace, cost per lead trend, anything flagged.
4. Propose at most 3 changes, ranked by impact, each through `propose_action`. Show the ones pending approval as a short numbered list and ask which to approve ("all", "1 and 3", "none").
5. Carry out approved ones via the `meta-ads` agent, following the `approvals` skill.
