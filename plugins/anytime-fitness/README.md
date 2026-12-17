# Technikolormedia.com x Anytime Fitness CANADA

A marketing team for your Anytime Fitness club, built by [Technikolor Media](https://www.technikolormedia.com) for franchise owners in Canada.

Corporate sets the campaign and the brand. These agents localize it for your club, on brand, in the systems you already use: the AF dashboard, Digital Stack, Club OS, your club inbox, and your ad and social accounts. You approve every change before it goes live.

## Eight agents, one per system

- **Dashboard**: reads what corporate is running (campaign, updates, deadlines, resources and the SOM) and keeps a shared campaign brief that every other agent works from. Checks and updates your club website and campaign landing pages, and handles management email.
- **Digital Stack**: finds the campaign's approved creatives, localizes them for your club and downloads them for each channel.
- **Club OS**: new and uncontacted leads, tours, follow-ups, missed payments, automated responses, and email and SMS campaigns for personal training and promotions, each checked against Canada's anti-spam law (CASL). Also handles one-to-one email with members and leads.
- **Meta Ads**: Facebook and Instagram performance checks, budget changes, copy edits and new lead campaigns with Anytime Fitness defaults.
- **Google Ads**: search, Performance Max and YouTube campaigns, including performance checks, negative keywords from search terms, budgets, responsive search ads and new campaigns.
- **YouTube**: channel checks, uploads (always Private first), titles and descriptions, scheduling and comment replies.
- **Google Business Profile** (read-only): reviews, rating, calls and listing health, with drafted review replies and posts for you to publish.
- **Social**: a weekly feed plan built from AF Canada's monthly social media calendar and the campaign brief, with on-brand captions. Publishes each post you approve to Facebook, Instagram, Google Business Profile and YouTube Shorts.

![Club performance dashboard](dashboard/dashboard-preview.png)

- **Club performance dashboard**: a private page in your Claude, styled like the Technikolor client portal, showing new members from ads against your goal, the ad-to-member funnel, ad spend against your cap, missed payments (counts only), leads and tours, social and Google reviews, the national campaign and approvals waiting. `/club-dashboard` builds it; it can refresh every morning.

- **Club OS & ABC**: reads ABC, where your membership agreements and payments are logged (current members, joins, cancellations, missed payments), and follows up in Club OS with payment reminders and lead follow-ups you approve. ABC is never changed.
- **Club Performance**: your home base. Shows the dashboard, compares clubs for multi-club owners, and `/monthly-review` builds the monthly check-in report.

## Built-in safeguards

- **You approve everything.** Nothing goes live, spends money or messages anyone without your yes, unless you turn on autopilot for a specific kind of change within limits you set.
- **Budget caps in code.** The Technikolor core program enforces monthly budget caps, daily change limits and required offer disclaimers.
- **Every action logged.** Each change is recorded, and `/weekly-report` summarizes the week.
- **On brand.** Every agent follows the Anytime Fitness brand guide, and the core blocks off-brand copy before you see it. Your club's brand pack stays private on your own computer.
- **Your accounts, your sign-ins.** The agents work in your own Chrome through Claude in Chrome. You sign in to each service yourself, and the agents never handle passwords or two-factor codes.
- **Member privacy.** The agents read member details only to do the task you asked for, and they never copy them into reports, logs or other systems.

## Getting started

1. Install the plugin and connect Claude in Chrome.
2. Run `/club-setup` to set your club's budgets, limits, approver and accounts.
3. Run `/brand-setup` with the private brand pack link Technikolor Media sends you.
4. Run `/agent-folders`: the MCP appears on the left as one pinned entry, **Anytime Fitness MCP · Club Performance**, that opens on your dashboard. Open it and say **set up my agents**, and all eight agents appear in a dropdown under it.
5. Your dashboard appears in Claude as soon as `/club-setup` finishes, with sample numbers until the first refresh. Run `/club-dashboard` once your accounts are signed in, and say yes to the 7:00 a.m. daily refresh.
6. Each morning, `/club-briefing` shows what the agents see and what needs your yes.

The core runs on macOS 13 or later (Apple silicon and Intel) and Windows 10 or later, with nothing else to install.

## Who it's for

Anytime Fitness franchise owners in Canada who work with Technikolor Media. Built with the written approval of Anytime Fitness Canada. Anytime Fitness and related marks belong to their owners. Questions: [technikolormedia.com](https://www.technikolormedia.com/anytime-fitness-marketing/).
