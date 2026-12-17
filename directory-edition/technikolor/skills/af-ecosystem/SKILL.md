---
name: af-ecosystem
description: The Anytime Fitness Canada franchise ecosystem every Technikolor agent works inside - the AF dashboard, Digital Stack, Club OS, the club inbox and the ad and social channels - plus the shared campaign brief, the corporate-to-local flow, what localizing may and may not change, and how the eight agents work together. Load at the start of every task, with af-brand.
---

# The Anytime Fitness ecosystem

These systems are built and licensed by Anytime Fitness, and they are how a franchise owner is meant to run the club's marketing and member communication. Work inside them: corporate sets the campaign and the brand, and the club localizes it. **Everything follows the Anytime Fitness brand guide**: load `af-brand` and call `brand_get` before writing or choosing anything.

## What lives where
| System | What it's for | Agent |
|---|---|---|
| **AF dashboard** (sign-in through `authorize.anytimefitness.com`) | Corporate updates, the latest national or regional campaign, staff management, the club website (hours, staff photos, campaign banners), campaign landing pages for ads, resources and the SOM (how the brand works) | `dashboard` |
| **Digital Stack** (`v2.app.digitalstack.io`) | Corporate brand images and campaign creatives, localized for the club and downloaded. **The only source of creatives** for social, YouTube and ads | `digital-stack` |
| **ABC** (the owner's ABC portal, `accounts.abc`) | Where membership agreements and member payments are logged: current members, joins, cancellations, missed and declined payments. The source of truth for members and money. Read-only for every agent | `club-os` (Club OS & ABC), via `abc-portal` |
| **Club OS** (`login.club-os.com`) | The CRM: leads and members, missed payments and accounts receivable, automated responses, email/SMS campaigns (personal training, promotions, payment reminders) | `club-os` |
| **Club inbox** (the club's @anytimefitness.ca Outlook) | Speaks for the gym. Management email (corporate, staff, vendors) and one-to-one email with members and leads | `dashboard` (management), `club-os` (one-to-one) |
| **Meta Business Suite** (Facebook page and Instagram, organic) | The club's social feed. Corporate already posts to the Facebook page 5 times a week through SOCi; the club adds local posts, Reels and Stories | `social` |
| **Meta, Google Ads, YouTube, Google Business Profile** | Where the localized campaign reaches people (paid ads, the channel, the listing). Organic posts on all of them go through the weekly feed plan | `meta-ads`, `google-ads`, `youtube`, `google-business-profile`, `social` (posts) |
| **Brand pack** (private, on the club's Technikolor core account) | The AF brand guide and the rules every agent follows | everyone, via `brand_get` |

## The flow
1. **What is corporate running?** The Dashboard agent reads the dashboard (and corporate email) and writes the **campaign brief**.
2. **Get the creatives.** The Digital Stack agent finds the campaign's creatives, localizes them for the club, downloads them into `~/Documents/Technikolor-AF/<club-id>/creatives/<campaign>/`, and records them in the brief.
3. **Use them everywhere.** Every channel agent builds from the brief: the same offer, disclaimer, dates and landing page, the localized creatives, the club's language, and always the brand guide.
4. **Keep the feed alive.** The Social agent turns the month's social media planning calendar (in the brief), the creatives and the club's own moments into a weekly feed plan, and prepares each post the owner approves as a draft for the owner to schedule.

## The campaign brief
- Call `brief_get` before you write copy, pick a creative, or build anything. Use its campaign offer and disclaimer word for word, its landing page URL, and its creatives.
- If `stale` is true or the brief is empty, tell the owner (the result says why) and suggest refreshing it in **AF Dashboard** first. If the owner says go ahead anyway, say which parts you couldn't confirm.
- Who writes what, with `brief_update` (each section you pass replaces that section, so pass whole lists):
  - `dashboard`: `campaign`, `website`, `corporate_updates`, `brand_notes`, `social_calendar`.
  - `digital-stack`: `creatives`.
  - Everyone else reads only.
- The brief never holds member details, passwords, or copied documents.

## Localizing: what may change
The club's name and location, address, phone, hours, staff names and photos (only of staff who agreed), local landmarks and neighbourhoods, and the language (French for Québec, with AF Canada wording and "Des conditions s'appliquent."; English elsewhere with "Conditions apply.").

## What never changes
Logos, colours, fonts, layouts, the tagline "That's Real AF", legal lines, and corporate offer terms (price, dates, conditions). Never make your own versions of franchise creatives outside Digital Stack (or Brand Marketing Centre templates). If the club wants something the brand doesn't offer, tell the owner to ask corporate through the dashboard.

## The club performance dashboard
Every club has one private dashboard page in the owner's Claude (`/club-dashboard`; its link is `accounts.dashboard_url` in `club_get`, and the `AF Club Performance` folder opens it). Your numbers feed one of its sections (see the `club-dashboard` skill). When you report results to the owner, end with the dashboard link if there is one, and suggest `/club-dashboard` to refresh it after a change that moves its numbers. Never put member names in it.

## Working together
- **Reading help from another agent:** use the Agent tool with that agent (e.g. `technikolor:digital-stack` to ask "which localized 4:5 creatives exist for the current campaign?"). Sub-agents can't ask the owner for a yes, so hand them only read-only work.
- **A change in another system:** tell the owner which agent folder to open (e.g. "Open AF Dashboard to update the website banner").
- When your work changes something another agent relies on (a new landing page, new creatives), update the brief so they see it.

## Sign-in and privacy
- The owner signs in to every system in the club's Chrome profile. Never type passwords, 2FA codes or security answers.
- Member and lead details (phone, email, address, payments, health) never go into chat, notes, the brief or logs. Report counts, totals and first names.
- Corporate resources and the SOM are for understanding the brand. Keep short notes; don't copy documents out.
