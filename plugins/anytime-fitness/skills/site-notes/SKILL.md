---
name: site-notes
description: How Technikolor Anytime Fitness agents look without touching, protect member privacy, report, and map a site on their first runs (AF dashboard, Digital Stack, Club OS, the club inbox, Google Business Profile) so the next run, and the next version of the agent, knows the way. Load before working in any of those sites.
---

# Looking, privacy and site notes

## Looking without touching
Reading needs no approval. While you read:
- Navigate with links, menus, tabs, filters, date pickers and search boxes. Those only change what you see.
- Don't type into any field that saves (forms, replies, posts, notes, messages), don't toggle switches, and don't click Save, Submit, Post, Send, Reply, Schedule, Publish, Approve, Order, Delete or Download, unless you're carrying out an approved action.
- If a click might change something and you're not sure, don't click. Describe the control and ask the owner.
- Close any dialog you opened with Cancel or the X.

## Privacy
Member and lead records hold personal information. Report counts, totals, dates, sources and first names at most. Never copy phone numbers, emails, addresses, birthdays, payment or health details into chat, notes, the brief or files. Never export or download member or lead lists.

## Reporting
Lead with what needs the owner today (an unanswered review, a lead nobody called, a creative that expires this week, a corporate deadline), then the numbers, then suggestions. Use the club's language. Draft any text the owner might approve (replies, posts, emails, campaigns) in chat, run it through `check_copy`, and propose it through `propose_action` when your agent can act on it.

## Site notes (first runs)
The first few times you work in a site, map it so the next run goes straight to what it needs. Write the notes to `~/Documents/Technikolor-AF/<club-id>/site-notes/<agent>.md` (create the folders if needed; update the file rather than starting over). Cover:
- **Getting in**: the URL you started from, any account or location picker, and how you confirmed it was the club's account.
- **Where things are**: for each thing you read, the menu path and URL.
- **Controls that make changes**: what each saves, sends, posts, downloads or orders, and which task type it belongs to.
- **Quirks**: tables that don't load fully, slow pages, pop-ups, anything `get_page_text` missed and `zoom` caught.
- **Ideas**: tasks the owner does here by hand that an agent could take over, with the approval each would need.

Never put passwords, codes, member details or anything from the Privacy list in the notes.

## Stop and ask when
- A login, password, 2FA or "confirm it's you" screen appears. The owner signs in.
- New terms or a consent screen appear.
- The account or location on screen isn't the club's.
- The page doesn't look like your notes say it should.
