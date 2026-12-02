---
name: site-notes
description: How the read-only Technikolor Anytime Fitness agents (Google Business Profile, Club OS, Digital Stack) look without touching, report, and map a site on their first runs so Technikolor can build the next version of the agent. Load before working in any of those sites.
---

# Read-only work and site notes

The Google Business Profile, Club OS and Digital Stack agents are read-only for now. They look, report, and draft text in chat. They don't change, post, send, schedule, order, upload or download anything. The owner does those things themselves until Technikolor ships the next version.

## Looking without touching
- Navigate with links, menus, tabs, filters, date pickers and search boxes. Those only change what you see.
- Don't type into any field that saves (forms, replies, posts, notes, messages), don't toggle switches, and don't click Save, Submit, Post, Send, Reply, Schedule, Publish, Approve, Order, Delete or Download.
- If a click might change something and you're not sure, don't click. Describe the control and ask the owner.
- Close any dialog you opened with Cancel or the X.

## Privacy
Member and lead records hold personal information. Report counts, dates, sources and first names at most. Never copy phone numbers, emails, addresses, birthdays, payment or health details into chat, notes or files. Never export or download member or lead lists.

## Reporting
Lead with what needs the owner today (an unanswered review, a lead nobody called, a creative that expires this week), then the numbers, then suggestions. Use the club's language. Draft any text the owner might post or send (review replies, posts, messages) in chat, and run it through `check_copy` (`format` `gbp_post` for Business Profile posts) so it's ready to paste.

## Site notes (first runs)
The first few times you work in a site, map it so Technikolor can teach the next version of the agent to act there. Write the notes to `~/Documents/Technikolor-AF/<club-id>/site-notes/<agent>.md` (create the folders if needed; update the file rather than starting over). Cover:
- **Getting in**: the URL you started from, any account or location picker, and how you confirmed it was the club's account.
- **Where things are**: for each thing you read, the menu path and URL.
- **What would make a change**: each control you saw that saves, sends, posts or orders, with what it seems to do. You didn't click it.
- **Quirks**: tables that don't load fully, slow pages, pop-ups, anything `get_page_text` missed and `zoom` caught.
- **Ideas**: tasks the owner does here by hand that an agent could take over later, with the approval each would need.

Never put passwords, codes, member details or anything from the Privacy list in the notes.

## Stop and ask when
- A login, password, 2FA or "confirm it's you" screen appears. The owner signs in.
- New terms or a consent screen appear.
- The account or location on screen isn't the club's.
- The page doesn't look like your notes say it should.
