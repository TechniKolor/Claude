---
name: meta-ads-manager
description: How to work in Meta Ads Manager for an Anytime Fitness club through Claude in Chrome — reading performance, changing budgets, editing ads, building campaigns with AF defaults.
---

# Working in Meta Ads Manager

Ads Manager: `https://adsmanager.facebook.com/adsmanager/manage/campaigns?act=<ad_account_id>` (the ad account ID is in the club profile under `accounts.meta_ad_account`).

## Reading performance
- Set the date range (top right) to "Last 7 days", then "This month".
- Columns: Performance (results, cost per result, amount spent, reach, frequency) is enough. Add CTR via Columns → Customize if needed.
- Read the table with `get_page_text` / `read_page` rather than screenshots where possible.

## Changing a daily budget
- Find where the budget lives: campaign (Advantage campaign budget) or ad set. Click the budget cell, edit, then the change only applies on **Publish** (top right, "Review and publish").
- In the publish dialog, make sure only the one campaign/ad set you proposed is listed. If other drafts appear, stop and tell the owner — never publish them.

## Building a campaign (AF defaults, unless the owner says otherwise)
- Objective: Leads (instant form) or Traffic → landing page views to the club's AF landing page with `?location_id=<af_location_id>`.
- Budget at ad set level; audience: the club's saved audience if there is one, otherwise ~10–15 km radius around the club, 18–65.
- Placements: Facebook + Instagram only (turn off Audience Network, Messenger, Threads, WhatsApp).
- Creatives: franchise Digital Stack files as-is. Turn off all Advantage+ creative enhancements and AI generation; skip Meta's "duplicate this ad" offer.
- Copy: English (BC), short, offer + urgency + "Conditions apply." when there's a price or free offer.

## Uploading files
Meta's Upload opens a native file picker the agent can't use. In the page, temporarily override `HTMLInputElement.prototype.click` so the file input is attached to the DOM, click Upload, attach files with `file_upload`, then restore the original `click`.

## Stop and ask when
- A login, password, 2FA, or "confirm it's you" screen appears.
- Meta shows new terms to accept.
- The page layout doesn't match these notes.
