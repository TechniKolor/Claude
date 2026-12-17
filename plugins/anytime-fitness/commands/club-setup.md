---
description: Set up (or update) your Anytime Fitness club profile — budgets, limits, approver, campaigns, alerts, pre-approvals.
---
Set up this club in the `technikolor-core` server. **Owners with several clubs:** set up one club at a time (each gets its own club ID, profile and dashboard), then run `/agent-folders` once for all of them. Ask the owner one short question at a time, and skip anything they've already told you:

1. Club name and a short ID (e.g. "Anytime Fitness Downtown" → `downtown`), AF location ID, province. Language follows the province: QC → `fr`, everywhere else → `en`, unless the owner says otherwise.
2. Who approves changes (name).
3. Monthly ad caps per channel (Meta, Google) in CAD.
4. Biggest daily budget change allowed in one step (default 20%). Bigger changes get split into daily steps.
5. Meta ad account ID (from `act=...` in the Ads Manager URL) and any saved audience name.
6. The club's other accounts, one at a time, skipping any the club doesn't use. Save them under `accounts` (keys are merged, so one at a time is fine): the club's @anytimefitness.ca email address (`club_email`), the club or location name in the AF dashboard (`dashboard`), Google Ads customer ID (`google_ads`, e.g. 123-456-7890), YouTube channel handle or URL (`youtube_channel`), the Business Profile name as it shows on Google (`business_profile`), the Facebook page name or URL (`facebook_page`), the Instagram handle (`instagram`), the Meta Business Suite / business portfolio name (`meta_business`), the ABC portal's web address (`abc`) and the club's ABC club number (`abc_club`), the location name in Club OS (`club_os`) and in Digital Stack (`digital_stack`), and the name of the Chrome profile where the club's accounts are signed in (`chrome_profile`, e.g. "AF The Grand").
7. **Running campaigns and their intended daily budgets**, on Meta and Google. Ask which campaigns or ad sets are running and what each should spend per day. Save them under `campaigns`, keyed by ID, with `channel` `meta` or `google`. If the owner isn't sure, offer to read the IDs with the `meta-ads` or `google-ads` agent (read-only) and confirm with them.
8. Alert thresholds. Show the defaults and ask if they want any changed: cost per result up 30%, CTR down 25%, frequency over 3, budget off by 5% from intended, cap warning at 90%.
9. Dry run? Default **yes** for the first week. On Meta, dry run means the agents look and report but don't touch any field.

Save everything with `club_setup`. Then offer pre-approvals, for example: "Want to pre-approve any routine changes? For example, daily Meta budget changes up to 15% and never above $X/day." For each yes, call `autopilot_set` with the limits and the owner's words. **Show the club its dashboard right away:** run `/club-dashboard <club_id> preview` so a private dashboard page with the club's name appears in the owner's Claude (sample numbers, clearly marked as a preview until the agents' first real refresh), and give the owner its link. Finish with a short summary of the saved profile and autopilot rules, then offer `/brand-setup` to install the brand pack and `/agent-folders` to put the eight agents on the left side of Claude, and suggest starting in AF Dashboard to build the campaign brief.

Never ask for passwords. Tell the owner: "Sign in to each account (AF dashboard, club email, Club OS, Digital Stack, Meta, Google Ads, YouTube, Business Profile) in the club's Chrome profile yourself and stay signed in; the agents work in that browser."
