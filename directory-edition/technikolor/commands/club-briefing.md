---
description: Morning briefing for your club — what the agents see, what they recommend, and which drafts need your yes.
argument-hint: "[club-id]"
---
Run a briefing for club `$ARGUMENTS`. If no club is given, use the only club profile, or ask.

1. Call `club_get`, `brief_get`, and `list_actions` with status `pending_approval`. Start the briefing with the club performance dashboard link (`accounts.dashboard_url`); if there's none, offer `/club-dashboard` to create it. Lead with what corporate is running (the brief's campaign and newest corporate updates). If the brief is stale, say so and suggest AF Dashboard.
2. Have the `meta-ads` agent do the read-only "Performance check" from the `meta-ads-manager` skill, including `pace_check`. If the profile has `accounts.google_ads`, have the `google-ads` agent do the same from `google-ads-manager`.
3. Summarize in 15 lines or fewer, in the club's language:
   - spend vs cap pace (including Meta's maximum daily spend)
   - cost per result and CTR trends
   - every flag `pace_check` raised, including live budgets that don't match intended budgets
   - unpublished edits and drafts waiting in Meta, and Google's auto-applied recommendations or conversion tracking problems
4. Propose at most 3 changes, ranked by impact, each through `propose_action`. Budget changes over the limit go through `plan_budget_steps`. List the pending ones as a short numbered list with their warnings, and ask which to approve ("all", "1 and 3", or "none").
5. Have the agent for each channel (`meta-ads` or `google-ads`) prepare the approved ones as drafts or change sheets, following the `approvals` skill, and tell the owner where each one is and what to click to publish it. In dry run, look only.
