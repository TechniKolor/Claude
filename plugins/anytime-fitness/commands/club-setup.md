---
description: Set up (or update) your Anytime Fitness club profile — budgets, limits, approver, pre-approvals.
---
Set up this club in the `technikolor-core` server. Ask the owner, one short question at a time (skip what they've already told you):

1. Club name and a short ID (e.g. "Anytime Fitness Downtown" → `downtown`), AF location ID, province.
2. Who approves changes (name).
3. Monthly ad caps per channel (Meta, Google) in CAD.
4. Biggest daily budget change allowed without extra caution (default 20%).
5. Meta ad account ID (from the URL `act=...` in Ads Manager) and any saved audience name.
6. Dry run? Default **yes** for the first week: agents go up to the final click and stop.

Save with `club_setup`. Then offer pre-approvals: "Want to pre-approve any routine changes? For example, daily Meta budget changes up to 15% and never above $X/day." For each yes, call `autopilot_set` with the limits and the owner's words. Finish by showing the saved profile and autopilot rules in a short summary.

Never ask for passwords. Tell the owner: "Sign in to Facebook/Meta in this Chrome yourself and stay signed in; I'll work in that browser."
