# Technikolor

Technikolor Media's AI marketing team for Anytime Fitness franchise clubs in Canada. Technikolor Media is an independent marketing agency; this plugin is not made by Anytime Fitness.

Eight agents, one per system in the Anytime Fitness ecosystem, localize what corporate runs for the club, on brand, with a read-only Club Performance hub as the owner's home base. **They work in drafts only:** they read, check and prepare, and the owner reviews and publishes, sends or applies every change themselves. Nothing is posted, sent, scheduled, boosted or spent by the plugin.

- **Dashboard**: what corporate is running, the shared campaign brief, change sheets for the club website and landing pages, and draft replies to management email.
- **Digital Stack**: the campaign's approved creatives, localized for the club and downloaded for the other agents.
- **Club OS & ABC**: reads ABC, where the club's membership agreements and payments are logged (current members, joins, cancellations, missed payments), and never changes it; in Club OS, drafts of lead follow-ups, payment reminders and member campaigns (checked against Canada's anti-spam law) and of one-to-one replies in the club inbox, for the owner to send.
- **Meta Ads** and **Google Ads**: performance checks, and budget changes, copy edits and new campaigns with Anytime Fitness defaults prepared as unpublished drafts or change sheets.
- **YouTube**: channel checks, upload packages (file, title, description, settings) and comment reply drafts.
- **Google Business Profile** (read-only): reviews and listing health; drafts replies.
- **Club Performance**: the owner's home base, read-only. Opens on the dashboard, compares clubs for multi-club owners, and starts the other eight agents when the owner says "set up my agents".
- **Social**: a weekly feed plan from AF Canada's social calendar, on-brand captions, and each approved post saved as a draft in Meta Business Suite (or ready to paste for Google Business Profile and YouTube Shorts) for the owner to schedule.

![Club performance dashboard](dashboard/dashboard-preview.png)

- **Club performance dashboard**: a private page in the owner's Claude showing new members from ads against the monthly goal, the ad-to-member funnel, ad spend against the cap, missed payments (counts only), leads and tours, social and Google reviews, the national campaign and approvals waiting. `/club-dashboard` builds it read-only and can refresh it every morning; right after `/club-setup` it shows sample numbers until the first refresh.

Commands: `/club-setup`, `/brand-setup`, `/agent-folders`, `/club-briefing`, `/club-dashboard`, `/weekly-report`, `/monthly-review` (the monthly check-in report, saved as a Gmail draft).

## How it works

The agents work in the owner's own signed-in Chrome through Claude in Chrome. The owner signs in to each service themselves; the agents never handle passwords or two-factor codes.

Every draft of something that would go live, spend money or message anyone is checked by the **Technikolor core**, a remote MCP server hosted by Technikolor Media at `https://mcp.technikolormedia.com/mcp`. It holds the club's profile, budget caps, daily change limits, banned wording, offer-disclaimer and brand rules, the approval queue and an append-only log. After the owner's yes, the agent prepares the draft and says where it is; the owner publishes or sends it.

## Getting started

1. **Become a Technikolor client.** Technikolor Media sets up your club's core account and sends you a private access code. Contact: https://www.technikolormedia.com/anytime-fitness-marketing/
2. **Install the plugin** and connect it: when Claude asks you to connect `technikolor-core`, a Technikolor sign-in page opens. Type your club access code there yourself (never paste it into a chat).
3. Start a new session and run `/club-setup`, then `/brand-setup <link>` with the private Google Drive link Technikolor Media shares with your club. The brand guide PDF stays in that Drive folder.
4. Connect Claude in Chrome, then run `/agent-folders`: one pinned entry, **Anytime Fitness MCP · Club Performance**, opens on your dashboard. Say **set up my agents** there and the eight agents appear under it.
5. Your dashboard appears in Claude as soon as `/club-setup` finishes, with sample numbers. Run `/club-dashboard` once your accounts are signed in, and say yes to the 7:00 a.m. daily refresh if you want it.

Each club account is sealed off: one club's profiles, approvals, logs and brand pack are never visible to another.

## Privacy

Privacy policy: https://www.technikolormedia.com/privacy-policy/

The core stores the club's profile, campaign brief, approvals and action log, and the club's brand rules, on Technikolor Media's hosting in North America (encrypted in transit; each club's data in its own folder, readable only by the core). It doesn't store passwords, member records or screenshots: screenshots stay on the owner's computer, and the core records only where they are.

## Services the agents work with, and where data goes

The plugin sends club data to one service of its own: the **Technikolor core** (`mcp.technikolormedia.com`, run by Technikolor Media), which keeps what's listed above. It keeps it while the club is a Technikolor client; on request, or when the club leaves, Technikolor Media deletes the club's account and its data.

Everything else happens in the owner's own signed-in accounts, through Claude in Chrome. The agents read from these services and, after the owner approves, leave drafts there for the owner to publish or send:

| Service | Used by | What the agents do there |
|---|---|---|
| Meta Ads Manager and Meta Business Suite (Facebook, Instagram) | Meta Ads, Social | Read ad results; leave budget, copy and campaign edits unpublished; save post drafts |
| Google Ads | Google Ads | Read results; write change sheets for budgets, keywords and ads; leave new campaigns as drafts |
| YouTube Studio | YouTube, Social | Read channel stats and comments (uploads and replies are prepared for the owner) |
| Google Business Profile | Google Business Profile, Social | Read reviews and listing stats (posts and replies are drafted for the owner) |
| Google Drive | `/brand-setup` | Read the club's private brand pack folder |
| Gmail or Outlook (the club's @anytimefitness.ca inbox) | Dashboard, Club OS, `/weekly-report` | Read management and member email; save draft replies |
| ABC (the club's member and payment portal) | Club OS & ABC | Read member counts, joins, cancellations and past-due totals only; never changes anything |
| Club OS | Club OS & ABC | Read leads, tours and follow-ups; save campaign drafts where Club OS offers them |
| Anytime Fitness dashboard (`*.anytimefitness.com`), Digital Stack, SE Brands resource center | Dashboard, Digital Stack | Read corporate campaigns, resources and approved creatives; localize and download creatives when approved |

The dashboard's numbers (counts and totals only, never names) are saved in `~/Documents/Technikolor-AF/<club-id>/dashboard/` on the owner's computer and in a private page in the owner's own Claude account. They aren't sent to the Technikolor core, which keeps only the page's link.

Member and lead details the agents see in Club OS or the inbox are used for the task at hand. At most a first name reaches the Technikolor core, in an approval request or the action log; phone numbers, emails, addresses, birthdays, payment and health details never do, and member lists are never exported. Each service's own privacy policy covers what it keeps.

Anytime Fitness and related marks belong to their owners. © Technikolor Media.
