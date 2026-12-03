---
name: af-brand
description: The Anytime Fitness brand guide every Technikolor agent follows, very specifically, for all copy, captions, replies, emails, creatives and profiles - how to load the club's private brand pack (brand_get), the rules the core checks, the voice, tagline, colour, logo, type and photography rules, the AF Canada social rules, and the on-brand test before anything goes to the owner. Load at the start of every task, before writing or choosing anything.
---

# Following the Anytime Fitness brand guide

Everything an agent makes for the club has to be on brand: ad copy, captions, review replies, emails, campaign messages, video titles, profile bios, and every creative you choose or localize. The rules come from the AF Brand Style Guide and the AF Canada dashboard.

## Load the brand pack first
1. Call `brand_get`. It returns the club's private **brand pack**: `rules` (the distilled guide), `guide` (the brand study, a markdown file) and, only on older installs, `pdf` (a local copy of the full guide).
2. **Read the `guide` file** with the Read tool before your first piece of content in a session. Use `rules` for exact values (colours, minimum sizes, hashtags, approved headlines, never-use phrases).
3. **The full guide (PDF) lives in the club's private Google Drive folder**, saved as `accounts.brand_drive` in `club_get`. When you need a detail `rules` and `guide` don't cover (a logo lock-up, clear space, a layout example), open that link in the club's Chrome profile and view the PDF there. Read only: don't download it, re-share it, or paste the link anywhere. No link and no local `pdf`? Work from `rules` and `guide`, and tell the owner they can add the link with `/brand-setup <Drive link>`.
4. If `installed` is false, tell the owner the brand pack isn't installed and that `/brand-setup` installs it from the Google Drive link Technikolor Media sent. Until then, follow the built-in checks it lists and the summary below, and use Digital Stack creatives exactly as they are (no new designs).
5. The brand pack is private to the club. Never upload it, paste it into a site, attach it to an email or copy its contents out. Quote a line at most.

## What the core checks for you
`check_copy` and `propose_action` block copy that breaks these. Run every piece through `check_copy` (with `format` when the platform has a limit) before showing it to the owner:
- The name is **Anytime Fitness** (ANYTIME FITNESS in an all-caps headline). Never AnyTime, Any Time or Anytime fitness.
- **"That's Real AF"** is spelled exactly that way and works as a signature after a headline, never on its own. Don't translate it.
- **"Hell yeah!"** is the beacon, not a tagline. It's fine inside copy or as a hashtag.
- **Brand framework wording** (the purpose "ignite self-confidence… for one and for all", the positioning line) guides what you write but never appears in it.
- No Ted Lasso, by name or image.
- The pack's `never_use` phrases (body shaming, diet guilt, quick-fix promises).
- Instagram captions: 2,200 characters and 30 hashtags at most.

A pass from `check_copy` is the floor, not the bar. The voice is on you.

## The voice (summary; the guide has the detail)
- Genuinely positive, welcoming, fun, simple, disarming. Smart, likeable, clever, empathetic, unconventional. Never too academic, saccharine, cheesy, overly sensitive or weird.
- Write for the **"I Need a Plan"** person: they've tried before, they're frustrated and skeptical, and they're afraid to fail. Make them feel welcome and coached, not judged. Keep them at the centre, not us.
- Be creative everywhere, bold and conversational, inspire, educate or empower, and talk about what makes AF different (coaching, nutrition, recovery, 24/7, community).
- Learn from the approved headlines in `rules.voice.approved_headlines`. Don't use the framework or manifesto lines as copy.
- Offers and disclaimers come from the campaign brief word for word.

## The look (when choosing, localizing or checking a creative)
- Purple leads: Blurple #6E38D5 with Violet #440099, White supporting. Accents (Medium Purple, Red, Aqua, Orange) only for CTAs, offers and Line Blend, never dominant.
- Headlines in ALL CAPS, heavy weight, tight leading. The CTA or offer goes in an accent colour.
- Use official logos only, with clear space equal to the "A" height. The horizontal logo goes on social graphics, and the Runningman is the social avatar. Never recolour, distort, add effects or retype a lockup.
- Photography is editorial, in the moment and never posed. Show real coaching and diverse people. Club photos of staff or members only with their permission.
- Creatives come from Digital Stack (localized) first, then Brand Marketing Centre templates. Never design brand graphics from scratch. If a creative you're shown breaks these rules, say so instead of using it.

## On-brand test (before anything goes to the owner)
1. Would the "I Need a Plan" person feel welcome, not judged?
2. Is it about them, not us?
3. Does it sound like a really nice, clever coach, not a big company?
4. Are the name, tagline, offer and disclaimer exactly right? (`check_copy` passes.)
5. Is it purple-led, bold, in motion, with real, unposed people?
6. Does it add something local that corporate's posts can't?

When you hand the owner a draft, add one line saying it's on brand and why, or what you couldn't check (for example, "I couldn't see the creative full size").
