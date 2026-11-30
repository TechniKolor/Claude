---
description: Set up (or update) your Anytime Fitness club profile — budgets, limits, approver, campaigns, alerts, pre-approvals.
---
Set up this club in the `technikolor-core` server. Ask the owner one short question at a time, and skip anything they've already told you:

1. Club name and a short ID (e.g. "Anytime Fitness Downtown" → `downtown`), AF location ID, province. Language follows the province: QC → `fr`, everywhere else → `en`, unless the owner says otherwise.
2. Who approves changes (name).
3. Monthly ad caps per channel (Meta, Google) in CAD.
4. Biggest daily budget change allowed in one step (default 20%). Bigger changes get split into daily steps.
5. Meta ad account ID (from `act=...` in the Ads Manager URL) and any saved audience name.
6. **Running campaigns and their intended daily budgets.** Ask which campaigns or ad sets are running and what each should spend per day. Save them under `campaigns`, keyed by ID. If the owner isn't sure, offer to read the IDs from Ads Manager with the `meta-ads` agent (read-only) and confirm with them.
7. Alert thresholds. Show the defaults and ask if they want any changed: cost per result up 30%, CTR down 25%, frequency over 3, budget off by 5% from intended, cap warning at 90%.
8. Dry run? Default **yes** for the first week. On Meta, dry run means the agents look and report but don't touch any field.

Save everything with `club_setup`. Then offer pre-approvals, for example: "Want to pre-approve any routine changes? For example, daily Meta budget changes up to 15% and never above $X/day." For each yes, call `autopilot_set` with the limits and the owner's words. Finish with a short summary of the saved profile and autopilot rules.

Never ask for passwords. Tell the owner: "Sign in to Facebook/Meta in this Chrome yourself and stay signed in; I'll work in that browser."
