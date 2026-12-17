---
name: meta-ads-manager
description: How to work in Meta Ads Manager for an Anytime Fitness club through Claude in Chrome. Covers fast performance reads, budget changes (including budget sharing), creative settings (Advantage+, Essential enhancements, multi-advertiser), preparing unpublished drafts for the owner to publish, look-only dry runs, and drafting campaigns with AF defaults.
---

# Working in Meta Ads Manager

The ad account ID is in the club profile under `accounts.meta_ad_account`. Copy language follows the profile's `language` and `province`: Québec clubs get French (tutoiement, AF Canada wording, "Des conditions s'appliquent."), and other provinces get English ("Conditions apply.").

## Performance check (read-only)
Ads Manager's table only renders the columns that are on screen, so `get_page_text` misses most metrics. Use these instead:

1. **Use URL parameters for the date range and daily breakdown.** A bare `date=last_7d` is ignored. Use an explicit range:
   `https://adsmanager.facebook.com/adsmanager/manage/campaigns?act=<ad_account_id>&date=<YYYY-MM-DD>_<YYYY-MM-DD>,last_7d&time_breakdown=days_1`
   Swap `campaigns` for `adsets` or `ads` to drill down, and add `&selected_campaign_ids=<id>` to filter.
2. **Get a quick summary from the side panel.** Open the ad set's edit view. The right-hand panel shows results, cost per result and amount spent for the last 30 days without fighting the table.
3. **Read the table with zoom.** Narrow the columns first (Columns → Performance), then use `zoom` on the table region. Don't rely on scrolling: the scroll wheel often does nothing, so drag the horizontal scrollbar if you must.
4. Record for each active campaign and ad set:
   - live daily budget, and Meta's stated maximum daily spend if budget sharing is on
   - month-to-date spend, results, cost per result, frequency, CTR
   - cost per result and CTR change against the first days or the previous week
   - whether it has an "Unpublished edits" badge
5. Call `pace_check` with those observations and `days_left_in_month`. It compares them against the profile's intended budgets, the cap, and the alert thresholds. Report its flags. Don't apply your own thresholds.
6. Also report account-level items: the "Review and publish (N)" count, draft campaigns, ads with errors, and anything you couldn't read (for example "results from 22 campaigns, only 9 shown").

## Budgets
- **Where the budget lives.** It's either on the campaign (Advantage campaign budget) or on the ad set. With **"Ad set budget sharing"**, Meta states something like "we'll spend around $80 per day; maximum daily spend $140". Pass that maximum to `propose_action` as `max_daily_spend`.
- **The intended budget can differ from the name.** An ad set called "100$/jour" may have a live budget of $80. Trust the field, compare it to the profile's intended budget, and flag any gap.
- **Big changes go in steps.** If a change exceeds the daily change limit, use `plan_budget_steps` and propose one step per day.

## Preparing an approved draft
1. Open the **object's own edit view**: click the campaign, ad set or ad name, then Edit. Never edit inline in the table.
2. Check for an **"Unpublished edits"** badge on that object. If there is one, those edits would publish together with yours. Use "Review edits" to see what's there, and stop and ask the owner before going further.
3. Change only the approved field. Ads Manager saves it as an unpublished draft ("All edits saved").
4. **Don't click Publish**, and never "Review and publish (N)". Close the panel.
5. Screenshot the draft and call `record_result` with outcome `done`, a `note` saying "Draft ready:" and `evidence_files`. Tell the owner: open the object, check the edit, and click Publish in its edit panel (bottom right) to make it live.

## Dry run (look only)
Ads Manager auto-saves every edit as a draft ("All edits saved"), so a dry run never touches a field:
- Open the edit view, read the current value, and find the exact control that would change.
- Note any other unpublished edits on the object.
- Screenshot, then call `record_result` with outcome `dry_run`.

## Creative defaults (unless the owner says otherwise)
- Use franchise Digital Stack files as-is.
- **Advantage+ creative enhancements**: all off (music, animation, overlays, touch-ups, text improvements, image/video generation, translation).
- **Essential / Standard enhancements** (relevant comments, enhance CTA, adjust brightness and contrast): Meta turns these **on by default** in a separate group. Turn them off.
- **Multi-advertiser ads**: off.
- Advantage+ text generation and "optimize text per person": off.
- Skip Meta's "duplicate this ad" AI offer.
- Use task type `meta.creative_settings` for a draft of any of these changes on a live ad.

## Drafting a campaign (AF defaults)
Build it in Ads Manager and leave it as a draft: never click Publish. The owner reviews and publishes it.
- Objective: Leads (instant form) or Traffic → landing page views, sent to the club's AF landing page with `?location_id=<af_location_id>` and the profile's language path (`/fr-ca/` or `/en-ca/`).
- Budget at the ad set level. Audience: the club's saved audience if there is one; otherwise a 10–15 km radius around the club, ages 18–65.
- Placements: Facebook and Instagram only. Turn off Audience Network, Messenger, Threads and WhatsApp.
- Copy: offer, urgency and the disclaimer, in the club's language. Run it through `check_copy` before proposing.

## Uploading files
Meta's Upload button opens a native file picker the agent can't use. In the page, temporarily override `HTMLInputElement.prototype.click` so the file input is attached to the DOM, click Upload, attach the files with `file_upload`, then restore the original `click`.

## Stop and ask when
- A login, password, 2FA or "confirm it's you" screen appears.
- Meta shows new terms to accept.
- The object has unpublished edits you didn't make.
- The page layout doesn't match these notes.
