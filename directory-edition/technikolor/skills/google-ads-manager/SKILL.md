---
name: google-ads-manager
description: How to work in Google Ads for an Anytime Fitness club through Claude in Chrome. Covers performance reads, search terms and negative keywords, budgets (Google's 2x daily / 30.4x monthly rule), responsive search ad limits, pausing, bid strategies, look-only dry runs, auto-applied recommendations, change sheets the owner applies, and drafting campaigns with AF defaults.
---

# Working in Google Ads

The customer ID is in the club profile under `accounts.google_ads` (format 123-456-7890). Copy language follows the profile's `language` and `province`: Québec clubs get French, other provinces English. Offers carry the disclaimer ("Conditions apply." / "Des conditions s'appliquent.").

## Getting to the account
Open `https://ads.google.com/aw/overview`. If an account picker appears, choose the account whose customer ID matches the profile. Check the ID at the top of the page before reading anything. A manager (MCC) view lists several accounts; open the club's.

If the account opens in Google's simplified "Smart campaign" view (no left menu with Campaigns, Insights and reports, Tools), stop and describe what you see. These notes are for the standard view.

## Performance check (read-only)
1. **Date range.** Use the date picker at the top right: this month to date, plus "Compare" with the previous period when judging trends.
2. **Campaigns** (left menu → Campaigns). For each enabled campaign record: type (Search, Performance Max, Video, Demand Gen), status and any "Limited by budget" or "Eligible (Learning)" note, daily budget, cost month to date, conversions, cost per conversion, clicks, CTR, and the change in cost per conversion and CTR against the previous period.
   - The table may not all fit on screen. Try `get_page_text` first; if columns are missing, narrow them (Columns → modify) and use `zoom` on the table.
3. **Search terms** (Campaigns → Insights and reports → Search terms) for Search campaigns, last 30 days. Note terms that spent money with no conversions and don't fit a gym membership: jobs and careers, franchise or ownership, login and app support, other cities, unrelated businesses. These are candidates for negative keywords. Don't add them; propose them.
4. **Conversions** (Goals → Conversions → Summary). Report each conversion action's status. "Inactive", "No recent conversions" or "Misconfigured" means bidding and reporting can't be trusted. Say so first.
5. **Recommendations** (left menu). Report the optimization score and whether **auto-apply** is on for anything (Recommendations → Auto-apply). Auto-apply lets Google change budgets, keywords and ads without the owner. Report it; don't change it.
6. **Location settings** on each campaign (Settings → Locations → Location options). A local gym should target "Presence: people in or regularly in your locations". Flag "Presence or interest".
7. Call `pace_check` (channel `google`) with, per campaign: id, name, `live_daily_budget`, `month_spend`, `cost_per_result_change_pct`, `ctr_change_pct`, and `days_left_in_month`. Report its flags. Don't apply your own thresholds.

## Budgets
- **Google may spend up to 2× the average daily budget on a single day**, but never charges more than 30.4× the daily budget in a calendar month. A $20/day campaign can spend $40 one day and still be on plan. Don't flag a single high day, and don't pass `max_daily_spend` to `propose_action` for Google: the monthly limit already equals budget × 30.4, which is what the cap check uses.
- **Shared budgets** (Tools → Shared library → Budgets) feed several campaigns at once. Say so in the proposal, because changing one changes them all.
- **Big changes go in steps.** If a change exceeds the daily change limit, use `plan_budget_steps` and propose one step per day.
- Budget changes count in the month's cap from the day they're made: pass `days_remaining` for campaigns ending this month.

## Negative keywords
- Propose with `google.negative_keywords`: `keywords` (list), `match_type` (exact `[term]`, phrase `"term"`, broad `term`), and `level` (campaign, ad group, or a shared negative keyword list).
- Prefer phrase match for intent words ("jobs", "careers", "franchise"). Use exact match for one-off irrelevant searches.
- Never add a negative that would block the club's own name, "gym", "fitness", or the club's city.

## Responsive search ads
- Up to 15 headlines (30 characters each), 4 descriptions (90 each), 2 display paths (15 each). Run each through `check_copy` with `format` `google_headline`, `google_description` or `google_path` before proposing, then pass them as lists in `google.edit_copy`.
- Google can show any description with any headline, so when any part of the ad mentions an offer or price, **every description** carries the disclaimer ("Conditions apply."). Headlines don't need it. `propose_action` checks this across the whole ad.
- Editing an ad replaces it with a new one that goes back into Google's review and starts its stats fresh. Tell the owner that in the proposal.
- Bidding on "Anytime Fitness" brand terms or on other gyms' names: ask the owner first. Franchise rules may apply.

## Pausing and bid strategies
- `google.pause` for a campaign, ad group, ad or keyword. Say the item's current status and spend.
- `google.bid_strategy` for any change of strategy or target CPA/ROAS. A strategy change restarts learning for about a week. Say so.

## Preparing an approved change (change sheet)
Google Ads has no draft for budget, keyword, pause, ad or bidding edits: Save applies them. So you never edit those fields.
1. Open the item's own settings (campaign name → Settings, or the row's edit pencil) and read the current value. Don't type into it.
2. Write the change sheet in `~/Documents/Technikolor-AF/<club-id>/google-ads/changes-<YYYY-MM-DD>.md`: the item (campaign, ad group, ad or keyword, with its ID), the click path, the field, current value → approved new value, and anything to know (shared budget, learning restart, ad review).
3. Screenshot the current value and call `record_result` with outcome `done`, a `note` saying "Draft ready:" and `evidence_files`. Give the owner the sheet in chat; they make the change and click Save.

## Dry run (look only)
Google Ads applies edits on Save, and some panels save as you type, so a dry run never edits:
- Open the settings view, read the current value, and find the exact control and Save button that would be used.
- Screenshot, then call `record_result` with outcome `dry_run`.

## Drafting a campaign (AF defaults)
- Type: Search, goal Leads, unless the owner asks for Performance Max or Video.
- Networks: turn off Search partners and the Display Network for Search campaigns.
- Locations: radius around the club (10–15 km), "Presence" only. Languages: English, plus French in Québec.
- Ad schedule: all day (clubs are 24/7) unless the owner says otherwise.
- Bidding: Maximize conversions only when conversion tracking shows recent conversions. Otherwise ask the owner (Maximize clicks with a CPC limit is the usual fallback).
- Final URL: the club's AF page with `?location_id=<af_location_id>` and the profile's language path (`/en-ca/` or `/fr-ca/`).
- Keywords: gym, 24 hour gym, fitness centre, plus the club's city and neighbourhood, phrase match. Add the standard negatives (jobs, careers, franchise, salary, login).
- Propose the whole build as one `google.new_campaign` with the budget, dates, locations, headlines, descriptions and keywords. After the yes, build it in the campaign builder and leave it as a draft: stop before "Publish campaign" and exit (Google keeps it under Campaigns → Drafts). The owner reviews and publishes it.

## Stop and ask when
- A login, password, 2FA or "confirm it's you" screen appears.
- Google shows new terms, a billing problem, or a policy disapproval.
- The customer ID on screen doesn't match the profile.
- The page layout doesn't match these notes.
