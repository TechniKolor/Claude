# Technikolormedia.com x Anytime Fitness CANADA

Technikolor Media's AI marketing team for Anytime Fitness clubs in Canada, built with the written approval of Anytime Fitness Canada.

Eight agents, one per system in the Anytime Fitness ecosystem, localize what corporate runs for the club, on brand and behind the owner's approvals:

- **Dashboard**: what corporate is running, the shared campaign brief, the club website and landing pages, management email.
- **Digital Stack**: the campaign's approved creatives, localized for the club.
- **Club OS**: leads, tours, follow-ups, payment reminders and member campaigns (checked against Canada's anti-spam law), and one-to-one email from the club inbox.
- **Meta Ads** and **Google Ads**: performance checks, budget changes, copy edits and new campaigns with Anytime Fitness defaults.
- **YouTube**: channel checks, Private-first uploads, titles, descriptions, scheduling and comment replies.
- **Google Business Profile** (read-only): reviews and listing health; drafts replies.
- **Social**: a weekly feed plan from AF Canada's social calendar, on-brand captions, and approved posts to Facebook, Instagram, Google Business Profile and YouTube Shorts.

Commands: `/club-setup`, `/brand-setup`, `/agent-folders`, `/club-briefing`, `/weekly-report`.

## How it works

The agents work in the owner's own signed-in Chrome through Claude in Chrome. The owner signs in to each service themselves; the agents never handle passwords or two-factor codes.

Every change that goes live, spends money or messages anyone goes through the **Technikolor core**, a remote MCP server hosted by Technikolor Media at `https://mcp.technikolormedia.com/mcp`. It holds the club's profile, budget caps, daily change limits, banned wording, offer-disclaimer and brand rules, the approval queue, autopilot rules and an append-only action log. Nothing goes live without the owner's yes, unless the owner has turned on autopilot for that kind of change within set limits.

## Getting started

1. **Become a Technikolor client.** Technikolor Media sets up your club's core account and sends you a private access code. Contact: https://www.technikolormedia.com/anytime-fitness-marketing/
2. **Install the plugin** and connect it: when Claude asks you to connect `technikolor-core`, a Technikolor sign-in page opens. Type your club access code there yourself (never paste it into a chat).
3. Start a new session and run `/club-setup`, then `/brand-setup <link>` with the private Google Drive link Technikolor Media shares with your club. The brand guide PDF stays in that Drive folder.
4. Connect Claude in Chrome.

Each club account is sealed off: one club's profiles, approvals, logs and brand pack are never visible to another.

## Privacy

Privacy policy: https://www.technikolormedia.com/privacy-policy/

The core stores the club's profile, campaign brief, approvals and action log, and the club's brand rules, on Technikolor Media's hosting in North America (encrypted in transit; each club's data in its own folder, readable only by the core). It doesn't store passwords, member records or screenshots: screenshots stay on the owner's computer, and the core records only where they are.

Anytime Fitness and related marks belong to their owners. © Technikolor Media.
