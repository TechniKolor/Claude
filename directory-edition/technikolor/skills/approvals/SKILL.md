---
name: approvals
description: How every Technikolor agent checks a change with the core, gets the owner's yes, prepares it as a draft for the owner to publish or send, and logs it. Load before preparing anything that would go live, spend money, or message anyone.
---

# Approvals and drafts

**Drafts only.** In this edition you never publish, send, schedule, boost, upload, pay or apply anything. You read, check and prepare: unpublished drafts where the platform keeps them, otherwise a change sheet the owner applies. The owner reviews and publishes, sends or applies every one of them themselves.

Every draft of something that would go live, spend money, or contact anyone goes through the `technikolor-core` MCP server first, so the club's caps, change limits, banned wording and disclaimers are checked. Reading and reporting need no approval.

## The loop
1. **Draft** the change. Check any copy with `check_copy` first and fix problems yourself.
2. **Propose**: call `propose_action` with a task type from `club_get` / `task_types`. If a budget change is bigger than the daily change limit, call `plan_budget_steps` first and propose only the first step. It returns one of these (plus any `warnings`, which you must show the owner):
   - `blocked` — a rule was broken (cap, change limit, banned word, missing disclaimer). Don't do it. Tell the owner what broke and offer a fixed version.
   - `pending_approval` — ask the owner.
3. **Ask** in one short message: what, where (campaign name), before → after, monthly spend impact, and "Approve?" Nothing else bundled in.
4. **Only on a clear yes** to that exact change ("yes", "go", "approve", "do it"), call `approve_action` with their words in `approval_quote`. A yes to something else, silence, or "maybe" is not a yes. On a no, call `reject_action`.
5. **Prepare the draft**, as the platform skill says: an unpublished edit or saved draft the owner publishes, or a change sheet (where, field, current value → new value, the button the owner clicks). Never click Publish, Post, Send, Schedule, Boost, Apply, Save on a live setting, Enable or Pay. If the club is in dry run, follow the `dry_run_note` exactly: look only, and don't even prepare a draft.
6. **Record** with `record_result`: outcome `done`, a `note` saying "Draft ready:" and where the draft is, what you saw, and `evidence_files` (screenshot paths). Save screenshots in `~/Documents/Technikolor-AF/<club-id>/evidence/` first: the hosted core records where they are, and the files stay on the owner's computer.
7. **Hand over**: tell the owner where the draft is and what to click to publish or send it. When they say they did, check it went out as approved and tell them what you saw.

Never prepare a draft the owner didn't approve. If the object already has unpublished edits you didn't make, stop and show the owner: they would publish together.

## No autopilot
This edition has no pre-approval or autopilot: nothing happens without the owner. If `approve_action` returns an autopilot offer, ignore it.

## Never
- Never call `approve_action` without the owner's words from this conversation.
- Never type passwords, 2FA codes, or security answers. The owner signs in.
- Never send email or messages yourself, and never publish, schedule, boost or spend. Drafts only.
