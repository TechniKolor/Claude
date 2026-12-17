---
description: Put the Anytime Fitness MCP on the left side of Claude as one entry - the Club Performance hub with your dashboard - with all eight agents in a dropdown under it, each with its own project folder.
argument-hint: "[club-id]"
---
Set up the Anytime Fitness agent folders for `$ARGUMENTS`. Call `club_list`: one club, it's the default; several (multi-club owners), use the one named in the arguments as the default or ask which; none, tell the owner to run `/club-setup` first and stop. Call `club_get` for each club's name.

1. **Folders.** Under `~/Documents/Technikolor-AF/Agents/` (on Windows, `%USERPROFILE%\Documents\Technikolor-AF\Agents\`), make sure these nine folders exist. If an older `AF Club OS` folder exists, rename it to `AF Club OS & ABC` (keep what's in it).

   | Folder | Agent | What it does |
   |---|---|---|
   | `AF Club Performance` | `technikolor:club-performance` | **Home base:** the club performance dashboard, how the club is doing, and the team |
   | `AF Meta Ads` | `technikolor:meta-ads` | Facebook and Instagram ads |
   | `AF Google Ads` | `technikolor:google-ads` | Google search, Performance Max and YouTube ads |
   | `AF YouTube` | `technikolor:youtube` | The club's YouTube channel |
   | `AF Google Business Profile` | `technikolor:google-business-profile` | Google listing and reviews (read-only for now) |
   | `AF Club OS & ABC` | `technikolor:club-os` | ABC: members and missed payments (read-only). Club OS: leads, follow-ups, payment reminders, campaigns, one-to-one email |
   | `AF Dashboard` | `technikolor:dashboard` | What corporate is running, the campaign brief, website and landing pages, management email |
   | `AF Digital Stack` | `technikolor:digital-stack` | Localized franchise creatives for every channel |
   | `AF Social` | `technikolor:social` | Weekly feed plan and approved posts on Facebook, Instagram, Google and YouTube; profile optimization |

2. **Make each folder run as its agent.** In each folder, write `.claude/settings.json` with `"agent"` set to that folder's agent. If the file already exists, change only the `agent` key and keep everything else.

3. **CLAUDE.md.** If a folder has no `CLAUDE.md`, write this, filled in:
   ```
   # AF <Agent name>
   This folder is the <Agent name> agent for <club name, or "<n> clubs: <names>">, from Technikolor Media.
   Every session here runs as `technikolor:<agent>` (set in .claude/settings.json).
   Default club: `<club-id>`. If the owner names another club, use that one.
   Reports and site notes go in ~/Documents/Technikolor-AF/<club-id>/.
   ```
   If a `CLAUDE.md` already exists, keep the owner's text and only update the `Default club:` line (add it if missing) and the `Every session here runs as` line.

4. **One entry on the left, with the agents as its dropdown.**
   - **In the Claude desktop app** (the `start_session` tool is available): start **one** session, in `AF Club Performance`, with `initiation` "user_asked", `context` "fresh", titled "Anytime Fitness MCP · Club Performance". Brief:
     "You're the home base of the owner's Anytime Fitness MCP. (1) Show the club performance dashboard for each club, as your agent instructions say. (2) Start one session in each of the other eight folders under `~/Documents/Technikolor-AF/Agents/` (AF Meta Ads, AF Google Ads, AF YouTube, AF Google Business Profile, AF Club OS & ABC, AF Dashboard, AF Digital Stack, AF Social), each with the folder as `cwd`, `initiation` "user_asked", `context` "fresh", titled with the agent's name, so they sit under you as a dropdown. Brief each one: 'Introduce yourself in three lines as <club name>'s <Agent name> agent: what you do, and what needs the owner's yes. Call `club_get` for `<club-id>` to confirm you can reach the club's profile. Don't open Chrome yet.' (3) If the sidebar tools are available, pin this session (`set_pinned` with "self") so the MCP is one pinned entry."
     The app may ask the owner to trust each folder. When it's done, the owner sees one pinned entry, **Anytime Fitness MCP · Club Performance**, that opens on the dashboard, with the eight agents listed under it.
   - **In a terminal:** print one line per folder for the owner to run, Club Performance first: `cd "~/Documents/Technikolor-AF/Agents/AF Club Performance" && claude`.

5. Finish with the table above, which sessions started, and: "Open **Anytime Fitness MCP · Club Performance** for your dashboard, or any agent under it. Each keeps its own history. Run `/agent-folders` again any time to repair them."

Don't create any other folders or files, and don't put passwords or account details in them.
