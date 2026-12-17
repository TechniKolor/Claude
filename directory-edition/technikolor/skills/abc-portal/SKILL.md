---
name: abc-portal
description: How Technikolor Anytime Fitness agents read ABC, the system where franchise owners' membership agreements and payments are logged - current members, new joins, cancellations and freezes, missed and declined payments and past-due totals - strictly read-only, counts and totals only. Load before opening ABC, or before reporting members, joins or missed payments.
---

# Reading ABC (members and payments)

ABC is where an Anytime Fitness owner's membership agreements and payments are logged. It is the **source of truth** for how many members the club has, who joined or cancelled, and who missed a payment. Club OS is where the club follows up. So: **read the numbers in ABC, follow up in Club OS.**

## Where
- The portal address is in the club profile as `accounts.abc`, and the club's ABC club number as `accounts.abc_club`. If either is missing, ask the owner once ("What's the web address you use to log in to ABC, and your club number there?") and save it with `club_setup` (`accounts: {"abc": "...", "abc_club": "..."}`; accounts are merged).
- Work in the club's Chrome profile (`accounts.chrome_profile`). The owner signs in. If ABC asks for a password, a code or a security question, stop and ask the owner.
- Multi-club owners: confirm the club number on screen matches `accounts.abc_club` before reading. A different club means stop and switch, or ask.
- Follow `site-notes`: look without touching, and map the screens the first time so the next run knows the way (where the member counts, the past-due or declined-payments report and the date range live).

## What to read (this month to date unless the owner asks otherwise)
| Number | Usually found in |
| --- | --- |
| Active members today | the club summary or member count report |
| New joins this month, and by sales source if ABC records one | the new-agreements or sales report |
| Cancellations and freezes this month | the cancellations / freezes report |
| Members with a missed or declined payment, and the total past due, by age (under 30, 30–60, over 60 days) | the past-due, declined-payments or collections report |
| Collected since the last check (count and dollars) | the same report, or payments received |

Screen names differ between ABC versions; use what the club's portal calls them and note it in the site notes.

## Rules (never break)
- **Read-only.** Never change anything in ABC: no payments, refunds, credits, freezes, cancellations, plan or agreement changes, member edits, and never open or edit card or bank details. If a screen has a button that would change something, don't click it.
- **Counts and totals only.** Never copy a member's name, contact details, agreement number, card details or single balance into chat, notes, the brief, logs, reports or the dashboard. A first name is fine only when the owner is working one member's follow-up with you.
- Never export, download or print member or payment lists.
- If ABC and Club OS disagree on who is past due, ABC wins; say so and let the owner decide.

## Handing off to Club OS
Past-due members are followed up in Club OS: a plain payment reminder (`clubos.campaign` with `purpose: "accounts_receivable"`) or a contact for the owner to log (`clubos.record_update`), each with the owner's yes through `propose_action`, prepared as a draft that the owner sends or logs. Report how many of ABC's past-due members have been contacted in Club OS and how many haven't.
