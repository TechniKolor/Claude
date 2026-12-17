# Moving a club from the GitHub install to the directory listing

Two editions of the same plugin, both named `technikolor` (shown as "Technikolor"). Until 0.6.5 the GitHub edition was named `anytime-fitness`; the directory refuses a plugin named after a brand alone.

| | GitHub edition (0.6.x) | Directory edition (0.7.x) |
|---|---|---|
| Install | `/plugin marketplace add TechniKolor/Claude`, then `/plugin install technikolor@technikolor-media` | From Claude's plugin directory |
| Technikolor core | Runs on the owner's computer (`plugins/anytime-fitness/core/bin`) | Hosted by Technikolor Media at `https://mcp.technikolormedia.com/mcp` |
| Club data | `~/.technikolor-af/<club_id>/` on the owner's computer | The club's account on the hosted core |
| Brand pack | `~/Documents/Technikolor-AF/brand/` | The club's account, installed by `/brand-setup` with `brand_install` |
| Sign-in | None (local) | The club's access code, typed once on the Technikolor sign-in page |
| Changes | The agents carry out each approved change (and autopilot rules) | **Drafts only**: the agents prepare unpublished edits, saved drafts and change sheets; the owner publishes, sends and applies them. No autopilot. |

Agents, skills, commands and core tool names are the same (agents are addressed as `technikolor:<agent>` in both), so agent folders, CLAUDE.md files and habits carry over. A club still on `anytime-fitness` 0.6.5 or earlier reruns `/agent-folders` after switching.

## Steps (about 15 minutes per club)

1. **Technikolor:** create the club's account (`account add <id> "<club name>"`) and send the owner the access code privately.
2. **Optional, Technikolor:** carry over the club's history. Ask the owner to zip `~/.technikolor-af/<club_id>/` (profile, brief, approvals, autopilot rules, log; not the `evidence` folder) and send it privately, then `account import`. Otherwise the owner just runs `/club-setup` again; the profile is a few questions.
3. **Owner:** in Claude, remove the GitHub edition so the two cores don't run side by side: `/plugin uninstall technikolor@technikolor-media` (or `anytime-fitness@technikolor-media` for 0.6.5 and earlier). Nothing on their computer is deleted.
4. **Owner:** install Technikolor from the plugin directory, start a new session, and connect `technikolor-core` when asked (type `/mcp` if it doesn't ask). The Technikolor sign-in page opens: type the access code, then Connect.
5. **Owner:** run `/brand-setup <Drive link>` (same private Drive folder as before). Then `/club-setup` if step 2 was skipped.
6. **Check:** `/mcp` shows `plugin:technikolor:technikolor-core` connected; `club_list` shows the club; `/club-briefing` runs.
7. **Technikolor:** after a week on the hosted core, the owner may delete `~/.technikolor-af/` and `~/Documents/Technikolor-AF/brand/` from their computer. Keep `~/Documents/Technikolor-AF/<club-id>/` (reports, site notes, creatives, evidence screenshots).

## Rolling back

Uninstall the directory edition and reinstall the GitHub edition. Local data in `~/.technikolor-af/` is untouched unless the owner deleted it in step 7. Changes made while on the hosted core stay on the hosted account.

## If an access code leaks

`account rotate <id>` issues a new code and signs out every connection at once; the owner reconnects with the new code. `account disable <id>` blocks the account.
