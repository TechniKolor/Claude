---
description: Monthly review for each club (for the owner's monthly check-in with Technikolor Media) - last month vs the month before, from the dashboard history, with what worked, what didn't and the plan for next month.
argument-hint: "[club-id | all] [month YYYY-MM]"
---
Build the monthly review for `$ARGUMENTS`: one club, or `all` (default) for every club in `club_list`. The month is the one named, or last month. Load `club-dashboard`, `af-ecosystem` and `af-brand` first. Counts and totals only, never member names. Read-only: nothing in any account changes.

1. **Numbers.** For each club, read the last daily file of the month in `~/Documents/Technikolor-AF/<club_id>/dashboard/history/` (and the month before, for comparison). If the month has no history, run `/club-dashboard <club_id>` first if it's still the current month, or say the month wasn't tracked.
2. **For each club, one section:**
   - New members from ads vs goal, Meta vs Google, cost per new member, and the change from the month before.
   - Ads: spend vs cap, leads, cost per lead, best and worst campaign.
   - Members (from ABC): active members, joins, cancellations, net change; missed payments and dollars past due, how many were followed up in Club OS, and how much was collected.
   - Social and Google: followers, reach, rating, unanswered reviews.
   - Corporate: the campaigns that ran and what's coming next month.
   - Three things that worked, three to fix, and next month's plan (budget, offer from the brief, posts, follow-ups). Each fix names the agent that does it.
3. **Multi-club owners:** start with a one-table summary of all clubs (new members from ads, cost per new member, past due, net members), then a section per club.
4. **Save** it as `~/Documents/Technikolor-AF/reports/<YYYY-MM>-monthly-review.md`, and offer a Gmail **draft** to the owner (and to Technikolor Media, if the owner says so). Never send it.
5. **Monthly schedule.** If no monthly review is scheduled yet, offer once to schedule this on the 1st of each month at 8:00 a.m. Only create it on a yes.
