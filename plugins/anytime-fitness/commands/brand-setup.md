---
description: Install the club's private Anytime Fitness brand pack from the Google Drive link Technikolor Media sent (or from a local folder or .zip), or check that it's installed.
argument-hint: "[Google Drive folder link, or path to the brand pack folder or .zip]"
---
Install the Anytime Fitness brand pack on this computer so every agent follows the brand guide.

The brand pack is private and licensed to the club. Technikolor Media shares it with the owner as a **private Google Drive folder** (shared only with the club's Google account), never through GitHub or the plugin. The folder holds two small files, `brand-rules.json` and `brand-guide.md`, plus the full AF Brand Style Guide PDF. Only the two small files are installed on this computer; the PDF stays in Drive and agents open it there when they need it, so nothing large is downloaded.

1. **Where it goes:** `~/Documents/Technikolor-AF/brand/` (on Windows, `%USERPROFILE%\Documents\Technikolor-AF\brand\`).
2. **Already installed?** Call `brand_get`. If `installed` is true and no link or path was given, show the pack's `version`, the files it found and the saved Drive link (`accounts.brand_drive` in `club_get`), and stop: "The brand pack is installed. Run /brand-setup <Drive link> to update it."
3. **Find the pack.** Use `$ARGUMENTS` if given. If it's empty, ask the owner for the Google Drive link Technikolor Media sent. (A local folder or `Technikolor-AF-brand-pack*.zip` in Downloads, Desktop or Documents also works: then skip to step 6.)
4. **Save the link.** Find the club with `club_list` (one club: use it; several: ask which). Call `club_setup` with that `club_id` and `accounts: {"brand_drive": "<the link>"}` (accounts are merged, so nothing else changes). Agents use this link to view the full guide.
5. **Get the two small files from the Drive folder**, whichever way works first:
   - **Google Drive connector** (if this session has Google Drive tools): find the folder's files (`parentId` = the folder ID from the link), then download `brand-rules.json` and `brand-guide.md` and save them with the Write tool into a new temporary folder. Don't download the PDF.
   - **Claude in Chrome**, in the club's Chrome profile (`accounts.chrome_profile`): open the Drive folder, find each of the two files' IDs, and open `https://drive.google.com/uc?export=download&id=<file id>` for each so Chrome saves it to Downloads. Then copy them into a new temporary folder.
   - **By hand:** ask the owner to open the link, download just `brand-rules.json` and `brand-guide.md`, and tell you when they're in Downloads.
   If Drive says the owner has no access, stop: the folder is shared only with the club's Google account, so they need to be signed in to that account, or ask Technikolor Media to share it with them. Never change the folder's sharing.
6. **Check before installing.** `brand-rules.json` must be valid JSON with a `version`, and `brand-guide.md` must be there. (From a local folder or zip, unzip into a new temporary folder first; copy only `brand-rules.json`, `brand-guide.md` and any `*.pdf`.) Never run anything from the pack.
7. **Install.** Create the brand folder if needed. If a pack is already there, move the old files into `brand/previous-<today's date>/` first. Then copy the new files in.
8. **Confirm.** Call `brand_get` again. It must say `installed: true`. Then run `check_copy` for the club on "We build more than muscle here. That's Real AF." (should pass) and "That's Real AF" (should be blocked as a standalone tagline) to show the checks work.
9. Finish with: the version installed, where it lives, that the full PDF guide stays in the club's private Drive folder, and "Every agent now reads it before writing anything. Keep the folder and its link private: don't share it, re-share the Drive folder, or post the link anywhere."

Never upload, email or share the brand pack or its Drive link, never change the Drive folder's sharing, and never put any of it in the plugin or a GitHub repository.
