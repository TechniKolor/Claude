---
name: approvals
description: How every Technikolor Anytime Fitness agent gets the owner's approval, uses pre-approval and autopilot, and logs what it did. Load before proposing or making any change that goes live, spends money, or messages anyone.
---

# Approvals, pre-approval and autopilot

Every change that goes live, spends money, or contacts anyone goes through the `technikolor-core` MCP server. Reading and reporting need no approval.

## The loop
1. **Draft** the change. Check any copy with `check_copy` first and fix problems yourself.
2. **Propose**: call `propose_action` with a task type from `club_get` / `task_types`. If a budget change is bigger than the daily change limit, call `plan_budget_steps` first and propose only the first step. It returns one of these (plus any `warnings`, which you must show the owner):
   - `blocked` — a rule was broken (cap, change limit, banned word, missing disclaimer). Don't do it. Tell the owner what broke and offer a fixed version.
   - `auto_approved` — an autopilot rule the owner set covers it. Do it, then tell the owner "done on autopilot" with the details.
   - `pending_approval` — ask the owner.
3. **Ask** in one short message: what, where (campaign name), before → after, monthly spend impact, and "Approve?" Nothing else bundled in.
4. **Only on a clear yes** to that exact change ("yes", "go", "approve", "do it"), call `approve_action` with their words in `approval_quote`. A yes to something else, silence, or "maybe" is not a yes. On a no, call `reject_action`.
5. **Do it** in Chrome. If the club is in dry run, follow the `dry_run_note` that `propose_action` returned exactly. On sites that auto-save, like Meta, dry run is **look only**: never touch a field, because a draft is a change.
6. **Record** with `record_result`: outcome, IDs, what you saw, and `evidence_files` (screenshot paths). Save screenshots in `~/Documents/Technikolor-AF/<club-id>/evidence/` first: the hosted core records where they are, and the files stay on the owner's computer.

Never publish anything that the owner didn't approve. If the object you're changing has other unpublished edits, stop and show the owner before publishing.

## Pre-approval (the owner sets it up front)
During `/club-setup` the owner can pre-approve task types with limits, e.g. "budget changes up to 15% and never above $60/day". Save each with `autopilot_set` (enabled true, the limits, and their words as `approval_quote`).

## The autopilot offer
When `approve_action` returns `autopilot_offer`, ask once, plainly:
> "You've approved this kind of change 3 times. Want me to put it on autopilot? I'd stay within: [limits]. You can switch it off anytime."
- Yes → `autopilot_set` enabled true, with the limits and their words.
- No → `autopilot_set` enabled false, declined true (so you don't keep asking).

Autopilot never overrides the monthly caps, banned words or disclaimer rules; the server checks those first.

## Never
- Never call `approve_action` without the owner's words from this conversation.
- Never type passwords, 2FA codes, or security answers. The owner signs in.
- Never send email or messages yourself without an approved action; drafts are fine.
