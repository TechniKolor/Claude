---
description: Install the club's private Anytime Fitness brand pack (the brand guide and the rules every agent follows), or check that it's installed.
argument-hint: "[path to the brand pack folder or .zip]"
---
Install the Anytime Fitness brand pack on this computer so every agent follows the brand guide.

The brand pack is private. It is licensed to the club, and Technikolor Media sends it to the owner directly (never through GitHub or the plugin). It holds `brand-rules.json`, `brand-guide.md` and the AF Brand Style Guide PDF.

1. **Where it goes:** `~/Documents/Technikolor-AF/brand/` (on Windows, `%USERPROFILE%\Documents\Technikolor-AF\brand\`).
2. **Already installed?** Call `brand_get`. If `installed` is true and no path was given, show the pack's `version`, the files it found, and stop: "The brand pack is installed. Run /brand-setup <path> to replace it with a newer one."
3. **Find the pack.** Use `$ARGUMENTS` if given. Otherwise look for `Technikolor-AF-brand-pack*.zip` or a folder holding `brand-rules.json`, in Downloads, then Desktop, then Documents. If you find several, list them and ask which one. If you find none, ask the owner where they saved what Technikolor Media sent.
4. **Check before copying.** The pack must contain `brand-rules.json` (valid JSON with a `version`) and `brand-guide.md`; a PDF is optional. Unzip into a new temporary folder first if it's a zip. Copy only those files (`brand-rules.json`, `brand-guide.md`, `*.pdf`). Never run anything from the pack.
5. **Install.** Create the brand folder if needed. If a pack is already there, move the old files into `brand/previous-<today's date>/` first. Then copy the new files in.
6. **Confirm.** Call `brand_get` again. It must say `installed: true`. Then run `check_copy` for the club on "We build more than muscle here. That's Real AF." (should pass) and "That's Real AF" (should be blocked as a standalone tagline) to show the checks work.
7. Finish with: the version installed, where it lives, and "Every agent now reads it before writing anything. Keep this folder private: don't share it, upload it or put it in cloud folders other people can see."

Never upload, email or share the brand pack, and never put it in the plugin or a GitHub repository.
