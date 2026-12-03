---
description: Put the eight Anytime Fitness agents on the left side of Claude, each as its own project folder that always runs as that agent.
argument-hint: "[club-id]"
---
Set up the eight agent folders for club `$ARGUMENTS`. If no club is given, call `club_list`: one club, use it; several, ask which should be the default; none, tell the owner to run `/club-setup` first and stop. Call `club_get` for the club's name.

1. **Folders.** Under `~/Documents/Technikolor-AF/Agents/` (on Windows, `%USERPROFILE%\Documents\Technikolor-AF\Agents\`), make sure these eight folders exist:

   | Folder | Agent | What it does |
   |---|---|---|
   | `AF Meta Ads` | `technikolor-club-marketing:meta-ads` | Facebook and Instagram ads |
   | `AF Google Ads` | `technikolor-club-marketing:google-ads` | Google search, Performance Max and YouTube ads |
   | `AF YouTube` | `technikolor-club-marketing:youtube` | The club's YouTube channel |
   | `AF Google Business Profile` | `technikolor-club-marketing:google-business-profile` | Google listing and reviews (read-only for now) |
   | `AF Club OS` | `technikolor-club-marketing:club-os` | Leads, members, payment reminders, campaigns, one-to-one email |
   | `AF Dashboard` | `technikolor-club-marketing:dashboard` | What corporate is running, the campaign brief, website and landing pages, management email |
   | `AF Digital Stack` | `technikolor-club-marketing:digital-stack` | Localized franchise creatives for every channel |
   | `AF Social` | `technikolor-club-marketing:social` | Weekly feed plan and approved posts on Facebook, Instagram, Google and YouTube; profile optimization |

2. **Make each folder run as its agent.** In each folder, write `.claude/settings.json` with `"agent"` set to that folder's agent. If the file already exists, change only the `agent` key and keep everything else.

3. **CLAUDE.md.** If a folder has no `CLAUDE.md`, write this, filled in:
   ```
   # AF <Agent name>
   This folder is the <Agent name> agent for <club name>, from Technikolor Media.
   Every session here runs as `technikolor-club-marketing:<agent>` (set in .claude/settings.json).
   Default club: `<club-id>`. If the owner names another club, use that one.
   Reports and site notes go in ~/Documents/Technikolor-AF/<club-id>/.
   ```
   If a `CLAUDE.md` already exists, keep the owner's text and only update the `Default club:` line (add it if missing).

4. **Show them on the left side.**
   - **In the Claude desktop app** (the `start_session` tool is available): for each folder, start one session there with the folder as `cwd`, `initiation` "user_asked", `context` "fresh", titled with the agent's name (e.g. "Google Ads"). Brief: "Introduce yourself in three lines as <club name>'s <Agent name> agent: what you do, and what needs the owner's yes. Call `club_get` for `<club-id>` to confirm you can reach the club's profile. Don't open Chrome yet." The app may ask the owner to trust each folder. Each session then shows under its folder's name; the owner picks one to talk to that agent.
   - **In a terminal:** print one line per folder for the owner to run: `cd "~/Documents/Technikolor-AF/Agents/AF Google Ads" && claude`.

5. Finish with the table above, which sessions started, and: "Open any of them to work with that agent. Each keeps its own history. Run `/agent-folders` again any time to repair them."

Don't create any other folders or files, and don't put passwords or account details in them.
