---
name: club-dashboard
description: The club performance dashboard every Technikolor Anytime Fitness club gets - what each agent reads for it (new members from ads, the ad-to-member funnel, ads, missed payments, leads and tours, social, corporate, the team and approvals), the exact data.json format, the privacy rules (counts only, never member names), and how the page is published and refreshed in the owner's Claude. Load before /club-dashboard or when an agent is asked for its dashboard numbers.
---

# The club performance dashboard

One page in the owner's own Claude that shows the club's performance, styled like the Technikolor customer portal and the AF brand guide. The page is the `html` block in this skill's `page.md` (written out as `index.html` by `/club-dashboard`, with the logo built in); it reads its numbers from **`data.json`** next to it. The agents fill `data.json` by reading the club's own accounts in the club's Chrome profile. Nothing on the page is typed by hand.

## Privacy (never break)
- **Counts and totals only.** Never put a member's or lead's name, email, phone, address, agreement number, card details or a single member's balance in `data.json`, the page, a log or a report. "14 overdue, $2,180 total" is fine; "Jane owes $180" is not.
- The page is **private to the owner** in their Claude. Never share it, change who can see it, or publish it anywhere else. The owner shares it themselves if they want to.
- Read only. Building the dashboard never changes anything in any account; it needs no approvals.

## Who reads what
Each agent reads its own section, in the club's Chrome profile (`accounts.chrome_profile`), following its usual skills (`site-notes`, `meta-ads-manager`, `google-ads-manager`, `youtube-studio`). Period = the current calendar month to date, in the club's time zone, unless the owner asks for another.

| Section in data.json | Agent | Where | What to read |
| --- | --- | --- | --- |
| `new_members` | club-os | ABC (joins, `abc-portal`) matched with Club OS lead sources | New members who joined this month, by lead source (ABC's sales source, or the lead's source in Club OS). `meta` = source Facebook, Instagram or Meta; `google` = Google, Google Ads or YouTube; everything else (walk-in, referral, website, other) goes in `other_joins`. `from_ads` = meta + google. Also last month's `from_ads`. `goal` = the owner's monthly goal from the profile (`accounts.goal_new_members_from_ads`), or ask once. If the club doesn't record lead sources, set `method` to `"estimated"` and use the ad platforms' reported conversions for meta/google, and say so in the note. |
| `funnel` | meta-ads + google-ads + club-os | Ads Manager, Google Ads, Club OS | Ad clicks this month (Meta link clicks + Google clicks), leads (Meta leads/forms + Google conversions + Club OS web leads from ads), tours booked from those leads (Club OS), new members (= `new_members.from_ads`). |
| `ads` | meta-ads, google-ads | Ads Manager, Google Ads | Month-to-date spend and leads per channel, the monthly cap from the profile, Meta's stated maximum daily spend if budget sharing is on, and leads per day (one number per day from the 1st to today) per channel. |
| `billing` | club-os | ABC past-due / declined-payments report (`abc-portal`), with Club OS for who was followed up | Members overdue this month (count and total dollars, from ABC), how many were recovered and the recovered total (ABC), how many were contacted in Club OS and are waiting, how many have not been contacted yet. Counts only. |
| `leads` | club-os | Club OS | Leads not contacted yet, tours booked in the next 7 days, tour show rate and tour-to-member rate this month (0 to 1). |
| `social` | social, youtube, google-business-profile | Meta Business Suite, YouTube Studio, Business Profile | Facebook and Instagram followers, change this month, reach last 7 days, and reach for each of the last 8 weeks; YouTube subscribers, change, views last 7 days and 8 weekly views; Google rating, review count, unanswered reviews, calls and direction requests (last 28 days). |
| `corporate` | dashboard (+ digital-stack) | AF dashboard, Digital Stack, the campaign brief (`brief_get`) | The current national campaign's name, start and end dates and the club's local offer (word for word, with its disclaimer); up to 3 upcoming deadlines; the 3 newest corporate updates with dates. |
| `approvals` | — | technikolor-core `list_actions` (status `pending_approval`) | Each pending action's short summary and which agent proposed it. |
| `team` | — | this refresh | One entry per agent: when it last ran in this refresh and whether it finished (`done`), is waiting on the owner (`waiting`), or couldn't run (`off`, with the reason in `does`). |

If an agent can't read something (not signed in, page changed, the club doesn't use that service), **leave that section out of data.json** and say why in the summary. The page then shows "Not read yet" for that box only. Never guess or carry a number over from a different month.

## data.json format
Dates are `YYYY-MM-DD`; times are local `YYYY-MM-DDTHH:MM:SS` with no time zone; money is CAD, whole dollars or two decimals; rates are 0 to 1.

```json
{
  "sample": false,
  "club": {"name": "Anytime Fitness The Grand", "short": "The Grand", "place": "Surrey, BC"},
  "updated": "2026-12-17T07:00:00",
  "period": {"label": "December 2026, to date", "start": "2026-12-01", "today": "2026-12-17", "days_in_month": 31},
  "sources": {
    "ads": {"from": "Meta Ads Manager · Google Ads", "read_at": "2026-12-17T07:02:00"},
    "members": {"from": "Club OS · counts only, no names", "read_at": "2026-12-17T07:06:00"},
    "social": {"from": "Facebook · Instagram · YouTube · Google", "read_at": "2026-12-17T07:09:00"},
    "corporate": {"from": "AF dashboard · Digital Stack", "read_at": "2026-12-17T07:11:00"}
  },
  "new_members": {"from_ads": 23, "goal": 30, "meta": 15, "google": 8, "other_joins": 11, "last_month_from_ads": 18, "method": "lead source"},
  "funnel": [{"step": "Ad clicks", "value": 3920}, {"step": "Leads", "value": 212}, {"step": "Tours booked", "value": 61}, {"step": "New members", "value": 23}],
  "ads": {
    "meta": {"spend": 860, "cap": 1500, "leads": 148, "max_daily": 140},
    "google": {"spend": 380, "cap": 800, "leads": 64},
    "daily_leads": {"meta": [6, 7, 5], "google": [3, 4, 2]}
  },
  "billing": {"overdue_members": 14, "overdue_amount": 2180, "recovered_members": 5, "recovered_amount": 940, "contacted_waiting": 4, "not_contacted": 5},
  "leads": {"uncontacted": 6, "tours_next_7_days": 12, "tour_show_rate": 0.72, "close_rate": 0.38},
  "social": [
    {"name": "Facebook", "followers": 2840, "change": 46, "reach_label": "Reach, last 7 days", "reach": 9200, "weekly": [6100, 6800, 7200, 6900, 7900, 8300, 8800, 9200]},
    {"name": "Instagram", "followers": 1960, "change": 71, "reach_label": "Reach, last 7 days", "reach": 6450, "weekly": [3900, 4200, 4700, 5100, 5000, 5600, 6100, 6450]},
    {"name": "YouTube", "followers": 214, "change": 5, "reach_label": "Views, last 7 days", "reach": 1120, "weekly": [640, 700, 820, 760, 900, 980, 1050, 1120]},
    {"name": "Google", "rating": 4.7, "reviews": 128, "unanswered": 2, "calls": 38, "directions": 64}
  ],
  "corporate": {
    "campaign": {"name": "…", "start": "2026-12-01", "end": "2026-12-24", "offer": "Local offer: Join for $1. Conditions apply."},
    "deadlines": [{"what": "…", "when": "2026-12-22"}],
    "updates": [{"what": "…", "when": "2026-12-15"}]
  },
  "approvals": [{"what": "Raise Meta daily budget $45 → $54", "agent": "Meta Ads"}],
  "team": [{"name": "AF Meta Ads", "initials": "MA", "color": "#6E38D5", "does": "Facebook and Instagram ads inside your monthly cap.", "last_run": "Today 7:02 a.m.", "status": "done", "status_label": "Done"}]
}
```

`daily_leads` has one number per day from the 1st to today (same length for both channels). `funnel` steps are in that order. Agent colours: Violet `#440099`, Blurple `#6E38D5`, teal `#0E9EA6`, orange `#E36A00`. Copy on the page follows `af-brand`; the corporate text is quoted as corporate wrote it.

## Where the files live
- Club folder: `~/Documents/Technikolor-AF/<club_id>/dashboard/` holds `data.json`, a copy of `index.html` (so the owner can also open it offline), and `history/<YYYY-MM-DD>.json` (one copy a day, kept 13 months, for "last month" comparisons).
- The published page: its link is saved in the club profile as `accounts.dashboard_url` (and its id as `accounts.dashboard_artifact`).
