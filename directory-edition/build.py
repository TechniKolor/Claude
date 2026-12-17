#!/usr/bin/env python3
"""Builds the directory edition of the Anytime Fitness plugin from the GitHub edition.

The GitHub edition (plugins/anytime-fitness) runs the Technikolor core on the owner's
computer. Claude's plugin directory doesn't accept programs, scripts or the `network`
field from unverified organizations, so the directory edition is the same skills,
agents and commands, with an .mcp.json that points at the hosted core only.

    python3 -I directory-edition/build.py [--url https://mcp.technikolormedia.com/mcp]

Writes directory-edition/technikolor/ (replacing it). Edit the GitHub edition
and rebuild; never edit the output by hand. Hosted-only wording lives in
directory-edition/overrides/ and in EDITS below.
"""
import argparse
import base64
import importlib.util
import json
import pathlib
import shutil
import sys

ROOT = pathlib.Path(__file__).resolve().parent.parent
SRC = ROOT / "plugins" / "anytime-fitness"
HERE = ROOT / "directory-edition"
OUT = HERE / "technikolor"
VERSION = "0.8.0"  # the directory edition's own version (0.7.0: first release with the hosted core)

# The directory refuses a plugin named after a brand alone, and a display name that reads as the
# brand's own or as endorsed by it. Both editions are named technikolor; the directory edition also
# gets its own description.
NAME = "technikolor"
DISPLAY_NAME = "Technikolor"
DESCRIPTION = ("Technikolor Media's AI marketing team for Anytime Fitness franchise clubs in Canada. "
               "Eight agents work in the club owner's own accounts: a Dashboard agent that keeps a shared campaign brief, "
               "Digital Stack for localized creatives, Club OS and the club inbox for leads and members, and Meta Ads, "
               "Google Ads, YouTube, Google Business Profile and Social agents, all following the brand guide and "
               "behind owner approvals. Made by Technikolor Media, an independent agency; not made by Anytime Fitness.")

PRIVACY_URL = "https://www.technikolormedia.com/privacy-policy/"

# Only these come across: no core/, no programs or scripts.
KEEP = ["agents", "commands", "skills", ".claude-plugin/icon.png", "LICENSE",
        "dashboard/dashboard-preview.png", "dashboard/sample-data.json"]

# The directory accepts no .html, so the dashboard page travels as a fenced block in a skill file;
# /club-dashboard writes it out as index.html before publishing (see the EDITS below). The directory
# also refuses commands and skills that name an image file, so the logo is embedded in the page as a
# data URI and the PNG isn't shipped.
PAGE_SRC = "dashboard/index.html"
PAGE_MD = "skills/club-dashboard/page.md"
PAGE_FENCE = "````"
LOGO = "dashboard/af-logo-white.png"

# Exact text replacements for things that differ when the core is hosted. Each must match.
EDITS = {
    "skills/approvals/SKILL.md": [
        ("`evidence_files` (screenshot paths). The server copies them into the club's evidence folder.",
         "`evidence_files` (screenshot paths). Save screenshots in `~/Documents/Technikolor-AF/<club-id>/evidence/` first: the hosted core records where they are, and the files stay on the owner's computer."),
    ],
    "LICENSE": [
        ("Built with the written approval of Anytime Fitness Canada. Anytime Fitness\nand related marks belong to their owners.",
         "Made by Technikolor Media, an independent agency; not made by Anytime Fitness.\nAnytime Fitness and related marks belong to their owners."),
    ],
    "commands/club-dashboard.md": [
        ("Copy `index.html` and `af-logo-white.png` from this plugin's `dashboard/` folder (`${CLAUDE_PLUGIN_ROOT}/dashboard/`) into the same folder if they're missing or older than the plugin's.",
         "Write the dashboard page into the same folder as `index.html`: it is the fenced `html` block in this plugin's `skills/club-dashboard/page.md` (`${CLAUDE_PLUGIN_ROOT}/skills/club-dashboard/page.md`), copied exactly, without the fence lines. Extract it with a shell command rather than retyping it, for example `awk '/^````html$/{f=1;next} /^````$/{f=0} f' \"${CLAUDE_PLUGIN_ROOT}/skills/club-dashboard/page.md\" > index.html`, and check the file starts with `<!DOCTYPE html>` and ends with `</html>`. Rewrite it on every run, so it matches this version of the plugin. The logo is built into the page, so there is no image file to copy."),
        ("publish a new private artifact from the three files (`index.html`, `af-logo-white.png`, `data.json`)",
         "publish a new private artifact from the two files (`index.html`, `data.json`)"),
        ("republish **only `data.json`** to it, so the page and logo stay as they are.",
         "republish **only `data.json`** to it, so the page stays as it is."),
    ],
    "skills/club-dashboard/SKILL.md": [
        ("The page is `dashboard/index.html` in this plugin plus `af-logo-white.png`;",
         "The page is the `html` block in this skill's `page.md` (written out as `index.html` by `/club-dashboard`, with the logo built in);"),
        ("holds `data.json`, a copy of `index.html` and `af-logo-white.png` (so the owner can also open it offline)",
         "holds `data.json`, a copy of `index.html` (so the owner can also open it offline)"),
    ],
    "skills/af-ecosystem/SKILL.md": [
        ("| **Brand pack** (private, `~/Documents/Technikolor-AF/brand/`) |",
         "| **Brand pack** (private, on the club's Technikolor core account) |"),
    ],
}

SCRIPT_SUFFIXES = {".sh", ".py", ".js", ".mjs", ".cjs", ".ts", ".exe", ".bat", ".cmd", ".ps1", ".go", ".rb", ".pl"}


def load_drafts_only():
    spec = importlib.util.spec_from_file_location("drafts_only", HERE / "drafts_only.py")
    mod = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(mod)
    return mod


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--url", default="https://mcp.technikolormedia.com/mcp", help="the hosted core's MCP endpoint")
    args = ap.parse_args()
    if not args.url.startswith("https://"):
        sys.exit("--url must be https")

    if OUT.exists():
        shutil.rmtree(OUT)
    OUT.mkdir(parents=True)
    for rel in KEEP:
        src = SRC / rel
        if src.is_dir():
            shutil.copytree(src, OUT / rel)
        elif src.exists():
            (OUT / rel).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(src, OUT / rel)
    if not (OUT / "LICENSE").exists():
        shutil.copy2(ROOT / "LICENSE", OUT / "LICENSE")

    page = (SRC / PAGE_SRC).read_text()
    logo_ref = 'src="' + pathlib.Path(LOGO).name + '"'
    if page.count(logo_ref) != 1:
        sys.exit(f"{PAGE_SRC}: expected exactly one {logo_ref}")
    page = page.replace(logo_ref, 'src="data:image/png;base64,' + base64.b64encode((SRC / LOGO).read_bytes()).decode() + '"')
    if PAGE_FENCE in page:
        sys.exit(f"{PAGE_SRC} contains {PAGE_FENCE}; pick a longer fence")
    (OUT / PAGE_MD).write_text(
        "# Club dashboard page\n\n"
        "Generated from the GitHub edition's `" + PAGE_SRC + "`; never edit by hand. `/club-dashboard` writes the block below,\n"
        "exactly as it is and without the fence lines, to `index.html` next to the club's `data.json`.\n\n"
        + PAGE_FENCE + "html\n" + page + ("" if page.endswith("\n") else "\n") + PAGE_FENCE + "\n")

    # overrides replace files of the same path
    for f in (HERE / "overrides").rglob("*"):
        if f.is_file():
            dest = OUT / f.relative_to(HERE / "overrides")
            dest.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(f, dest)

    # drafts-only first (it matches the GitHub edition's wording), then the hosted-core edits
    drafts = load_drafts_only()
    edits = {}
    for table in (drafts.EDITS, EDITS):
        for rel, pairs in table.items():
            edits.setdefault(rel, []).extend(pairs)
    for rel, pairs in edits.items():
        p = OUT / rel
        text = p.read_text()
        for old, new in pairs:
            if text.count(old) != 1:
                sys.exit(f"{rel}: expected exactly one match for edit starting {old[:50]!r}")
            text = text.replace(old, new)
        p.write_text(text)

    manifest = json.loads((SRC / ".claude-plugin" / "plugin.json").read_text())
    manifest.pop("network", None)
    manifest["name"] = NAME
    manifest["displayName"] = DISPLAY_NAME
    manifest["description"] = DESCRIPTION
    manifest["version"] = VERSION
    manifest["privacyPolicyUrl"] = PRIVACY_URL
    (OUT / ".claude-plugin" / "plugin.json").write_text(json.dumps(manifest, indent=2, ensure_ascii=False) + "\n")
    mcp = {"mcpServers": {"technikolor-core": {"type": "http", "url": args.url}}}
    (OUT / ".mcp.json").write_text(json.dumps(mcp, indent=2) + "\n")

    left = [f"{p.relative_to(OUT)}: {w}" for p in OUT.rglob("*.md") for w in drafts.FORBIDDEN if w in p.read_text()]
    if left:
        sys.exit("live-action wording left in the drafts-only edition:\n  " + "\n  ".join(left))

    bad = [str(p.relative_to(OUT)) for p in OUT.rglob("*") if p.is_file() and
           (p.suffix.lower() in SCRIPT_SUFFIXES or p.stat().st_mode & 0o111 or p.read_bytes()[:2] == b"#!")]
    if bad:
        sys.exit("programs or scripts in the directory edition: " + ", ".join(bad))
    print(f"Built {OUT.relative_to(ROOT)} (version {manifest['version']}, core {args.url})")


if __name__ == "__main__":
    main()
