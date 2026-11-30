---
description: Morning briefing for your club — what the agents see, what they recommend, and what needs your yes.
argument-hint: "[club-id]"
---
Run a briefing for club `$ARGUMENTS`. If no club is given, use the only club profile, or ask.

1. Call `club_get`, `autopilot_status`, and `list_actions` with status `pending_approval`.
2. Have the `meta-ads` agent do the read-only "Performance check" from the `meta-ads-manager` skill, including `pace_check`.
3. Summarize in 15 lines or fewer, in the club's language:
   - spend vs cap pace (including Meta's maximum daily spend)
   - cost per result and CTR trends
   - every flag `pace_check` raised, including live budgets that don't match intended budgets
   - unpublished edits and drafts waiting in the account
4. Propose at most 3 changes, ranked by impact, each through `propose_action`. Budget changes over the limit go through `plan_budget_steps`. List the pending ones as a short numbered list with their warnings, and ask which to approve ("all", "1 and 3", or "none").
5. Have the `meta-ads` agent carry out the approved ones, following the `approvals` skill. In dry run, that means look only.
