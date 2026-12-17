"""Drafts-only wording for the directory edition (read by build.py).

The directory refuses plugins whose agents post, send, spend or order through the owner's
signed-in browser. In the directory edition the agents read, check, plan and prepare drafts
(unpublished edits, saved drafts, written change sheets); the owner reviews and publishes,
sends or applies each one. The GitHub edition is unchanged.

Each entry is (old, new): old must appear exactly once in that file of the GitHub edition,
so a wording change on main stops the build instead of slipping through.
"""

RULE = (
    "**Drafts only.** In this edition you never publish, send, schedule, boost, upload, pay or "
    "apply anything. You read, check and prepare: unpublished drafts where the platform keeps "
    "them, otherwise a change sheet the owner applies. The owner reviews and publishes, sends "
    "or applies every one of them themselves."
)

DRAFT_STEPS = (
    "**Prepare approved drafts**: after the owner's yes, prepare the draft (see the platform skill), "
    "then call `record_result` with outcome `done` and a `note` saying \"Draft ready:\" and where the draft is, and `evidence_files` "
    "(your screenshot paths). Tell the owner exactly where to find it and what to click to publish it."
)

EDITS = {
    # ---------- approvals ----------
    "skills/approvals/SKILL.md": [
        ("description: How every Technikolor Anytime Fitness agent gets the owner's approval, uses pre-approval and autopilot, and logs what it did. Load before proposing or making any change that goes live, spends money, or messages anyone.",
         "description: How every Technikolor agent checks a change with the core, gets the owner's yes, prepares it as a draft for the owner to publish or send, and logs it. Load before preparing anything that would go live, spend money, or message anyone."),
        ("# Approvals, pre-approval and autopilot\n\nEvery change that goes live, spends money, or contacts anyone goes through the `technikolor-core` MCP server. Reading and reporting need no approval.",
         "# Approvals and drafts\n\n" + RULE + "\n\nEvery draft of something that would go live, spend money, or contact anyone goes through the `technikolor-core` MCP server first, so the club's caps, change limits, banned wording and disclaimers are checked. Reading and reporting need no approval."),
        ("   - `auto_approved` — an autopilot rule the owner set covers it. Do it, then tell the owner \"done on autopilot\" with the details.\n", ""),
        ("5. **Do it** in Chrome. If the club is in dry run, follow the `dry_run_note` that `propose_action` returned exactly. On sites that auto-save, like Meta, dry run is **look only**: never touch a field, because a draft is a change.\n6. **Record** with `record_result`: outcome, IDs, what you saw, and `evidence_files` (screenshot paths). The server copies them into the club's evidence folder.",
         "5. **Prepare the draft**, as the platform skill says: an unpublished edit or saved draft the owner publishes, or a change sheet (where, field, current value → new value, the button the owner clicks). Never click Publish, Post, Send, Schedule, Boost, Apply, Save on a live setting, Enable or Pay. If the club is in dry run, follow the `dry_run_note` exactly: look only, and don't even prepare a draft.\n6. **Record** with `record_result`: outcome `done`, a `note` saying \"Draft ready:\" and where the draft is, what you saw, and `evidence_files` (screenshot paths). The server copies them into the club's evidence folder.\n7. **Hand over**: tell the owner where the draft is and what to click to publish or send it. When they say they did, check it went out as approved and tell them what you saw."),
        ("Never publish anything that the owner didn't approve. If the object you're changing has other unpublished edits, stop and show the owner before publishing.\n\n## Pre-approval (the owner sets it up front)\nDuring `/club-setup` the owner can pre-approve task types with limits, e.g. \"budget changes up to 15% and never above $60/day\". Save each with `autopilot_set` (enabled true, the limits, and their words as `approval_quote`).\n\n## The autopilot offer\nWhen `approve_action` returns `autopilot_offer`, ask once, plainly:\n> \"You've approved this kind of change 3 times. Want me to put it on autopilot? I'd stay within: [limits]. You can switch it off anytime.\"\n- Yes → `autopilot_set` enabled true, with the limits and their words.\n- No → `autopilot_set` enabled false, declined true (so you don't keep asking).\n\nAutopilot never overrides the monthly caps, banned words or disclaimer rules; the server checks those first.",
         "Never prepare a draft the owner didn't approve. If the object already has unpublished edits you didn't make, stop and show the owner: they would publish together.\n\n## No autopilot\nThis edition has no pre-approval or autopilot: nothing happens without the owner. If `approve_action` returns an autopilot offer, ignore it."),
        ("- Never send email or messages yourself without an approved action; drafts are fine.",
         "- Never send email or messages yourself, and never publish, schedule, boost or spend. Drafts only."),
    ],
    # ---------- meta ads ----------
    "agents/meta-ads.md": [
        ("Use for checking Meta ad performance, adjusting daily budgets, changing creative settings, editing ad copy, or building lead/traffic campaigns for the club. Works in the owner's signed-in Chrome through Claude in Chrome, and routes every change through the technikolor-core approval rules.",
         "Use for checking Meta ad performance and preparing drafts of budget changes, creative settings, ad copy and lead/traffic campaigns for the owner to publish. Works in the owner's signed-in Chrome through Claude in Chrome, checks every draft with the technikolor-core rules, and never publishes."),
        ("Technikolor's rules are enforced by the `technikolor-core` MCP server.\n",
         "Technikolor's rules are enforced by the `technikolor-core` MCP server.\n\n" + RULE + "\n"),
        ("- **Propose changes** through `propose_action`", "- **Propose drafts** through `propose_action`"),
        ("- **Carry out approved changes** in the object's own editor (see `meta-ads-manager`), then call `record_result` with IDs, what changed, and `evidence_files` (your screenshot paths).",
         "- " + DRAFT_STEPS),
        ("- Never change a field unless `propose_action` returned `auto_approved`, or the owner said yes and `approve_action` succeeded. **Ads Manager saves every edit as a draft the moment you make it**, so touching a field counts as a change.",
         "- Never change a field unless the owner said yes and `approve_action` succeeded. **Ads Manager saves every edit as an unpublished draft the moment you make it**, so touching a field prepares a draft."),
        ("- Publish only from the edit panel of the object you proposed. Never use the account-level \"Review and publish (N)\". If that object has other unpublished edits, stop and show the owner before publishing.",
         "- **Never click Publish** or the account-level \"Review and publish (N)\". The owner publishes. If the object already has unpublished edits you didn't make, stop and show the owner."),
    ],
    "skills/meta-ads-manager/SKILL.md": [
        ("description: How to work in Meta Ads Manager for an Anytime Fitness club through Claude in Chrome. Covers fast performance reads, budget changes (including budget sharing), creative settings (Advantage+, Essential enhancements, multi-advertiser), unpublished edits, look-only dry runs, and building campaigns with AF defaults.",
         "description: How to work in Meta Ads Manager for an Anytime Fitness club through Claude in Chrome. Covers fast performance reads, budget changes (including budget sharing), creative settings (Advantage+, Essential enhancements, multi-advertiser), preparing unpublished drafts for the owner to publish, look-only dry runs, and drafting campaigns with AF defaults."),
        ("## Making an approved change\n1. Open the **object's own edit view**: click the campaign, ad set or ad name, then Edit. Never edit inline in the table.\n2. Check for an **\"Unpublished edits\"** badge on that object. If there is one, its pending edits will publish together with yours. Use \"Review edits\" to see what's there, and stop and ask the owner before going further.\n3. Change only the approved field.\n4. Click the **Publish** button in that edit panel (bottom right). It publishes only this object. **Never** use the account-level \"Review and publish (N)\" button.\n5. Screenshot the result and call `record_result` with `evidence_files`.",
         "## Preparing an approved draft\n1. Open the **object's own edit view**: click the campaign, ad set or ad name, then Edit. Never edit inline in the table.\n2. Check for an **\"Unpublished edits\"** badge on that object. If there is one, those edits would publish together with yours. Use \"Review edits\" to see what's there, and stop and ask the owner before going further.\n3. Change only the approved field. Ads Manager saves it as an unpublished draft (\"All edits saved\").\n4. **Don't click Publish**, and never \"Review and publish (N)\". Close the panel.\n5. Screenshot the draft and call `record_result` with outcome `done`, a `note` saying \"Draft ready:\" and `evidence_files`. Tell the owner: open the object, check the edit, and click Publish in its edit panel (bottom right) to make it live."),
        ("- Note the Publish button that would be used and any other unpublished edits on the object.",
         "- Note any other unpublished edits on the object."),
        ("- Use task type `meta.creative_settings` for any of these changes on a live ad.",
         "- Use task type `meta.creative_settings` for a draft of any of these changes on a live ad."),
        ("## Building a campaign (AF defaults)\n",
         "## Drafting a campaign (AF defaults)\nBuild it in Ads Manager and leave it as a draft: never click Publish. The owner reviews and publishes it.\n"),
    ],
    # ---------- google ads ----------
    "agents/google-ads.md": [
        ("Use for checking Google Ads performance (search, Performance Max, YouTube video campaigns), adjusting daily budgets, adding negative keywords from search terms, pausing, editing responsive search ads, or building campaigns for the club. Works in the owner's signed-in Chrome through Claude in Chrome, and routes every change through the technikolor-core approval rules.",
         "Use for checking Google Ads performance (search, Performance Max, YouTube video campaigns) and preparing change sheets and draft campaigns for the owner to apply: daily budgets, negative keywords from search terms, pausing, responsive search ads and new campaigns. Works in the owner's signed-in Chrome through Claude in Chrome, checks every change with the technikolor-core rules, and never saves or publishes."),
        ("Technikolor's rules are enforced by the `technikolor-core` MCP server.\n",
         "Technikolor's rules are enforced by the `technikolor-core` MCP server.\n\n" + RULE + "\n"),
        ("- **Propose changes** through `propose_action` (channel `google`)", "- **Propose drafts** through `propose_action` (channel `google`)"),
        ("- **Carry out approved changes** in the campaign's own settings or editor (see `google-ads-manager`), then call `record_result` with IDs, what changed, and `evidence_files` (your screenshot paths).",
         "- " + DRAFT_STEPS),
        ("- Never change a field unless `propose_action` returned `auto_approved`, or the owner said yes and `approve_action` succeeded. Google applies most edits the moment you click Save.",
         "- Never click Save, Apply, Enable or Publish. Google applies most edits the moment Save is clicked, so budget, keyword, pause, ad and bidding changes are change sheets the owner applies; only a new campaign is built as a draft."),
        ("- Never apply Google's Recommendations, turn on auto-apply, or accept an \"Optimization score\" suggestion unless that exact change was proposed and approved.",
         "- Never apply Google's Recommendations, turn on auto-apply, or accept an \"Optimization score\" suggestion."),
    ],
    "skills/google-ads-manager/SKILL.md": [
        ("auto-applied recommendations, and building campaigns with AF defaults.",
         "auto-applied recommendations, change sheets the owner applies, and drafting campaigns with AF defaults."),
        ("## Making an approved change\n1. Open the item's own settings: click the campaign name → Settings, or the ad group / ad / keyword row's own edit pencil. Don't bulk-edit from a multi-select.\n2. Change only the approved field, then click **Save** in that panel.\n3. Screenshot the saved value and call `record_result` with `evidence_files`.",
         "## Preparing an approved change (change sheet)\nGoogle Ads has no draft for budget, keyword, pause, ad or bidding edits: Save applies them. So you never edit those fields.\n1. Open the item's own settings (campaign name → Settings, or the row's edit pencil) and read the current value. Don't type into it.\n2. Write the change sheet in `~/Documents/Technikolor-AF/<club-id>/google-ads/changes-<YYYY-MM-DD>.md`: the item (campaign, ad group, ad or keyword, with its ID), the click path, the field, current value → approved new value, and anything to know (shared budget, learning restart, ad review).\n3. Screenshot the current value and call `record_result` with outcome `done`, a `note` saying \"Draft ready:\" and `evidence_files`. Give the owner the sheet in chat; they make the change and click Save."),
        ("- Propose the whole build as one `google.new_campaign` with the budget, dates, locations, headlines, descriptions and keywords. Create it **paused** and enable it only after a second yes.",
         "- Propose the whole build as one `google.new_campaign` with the budget, dates, locations, headlines, descriptions and keywords. After the yes, build it in the campaign builder and leave it as a draft: stop before \"Publish campaign\" and exit (Google keeps it under Campaigns → Drafts). The owner reviews and publishes it."),
        ("## Building a campaign (AF defaults)\n", "## Drafting a campaign (AF defaults)\n"),
    ],
    # ---------- youtube ----------
    "agents/youtube.md": [
        ("Use for checking the club's YouTube channel (views, subscribers, top videos, comments, copyright claims), uploading videos and Shorts as Private, writing titles and descriptions, scheduling or publishing approved videos, and replying to comments. Works in YouTube Studio in the owner's signed-in Chrome through Claude in Chrome, and routes every change through the technikolor-core approval rules. YouTube ads belong to the google-ads agent.",
         "Use for checking the club's YouTube channel (views, subscribers, top videos, comments, copyright claims) and preparing upload packages (video file, title, description, settings) and comment reply drafts for the owner to upload and post. Works in YouTube Studio in the owner's signed-in Chrome through Claude in Chrome, checks every draft with the technikolor-core rules, and never uploads or posts. YouTube ads belong to the google-ads agent."),
        ("Technikolor's rules are enforced by the `technikolor-core` MCP server.\n",
         "Technikolor's rules are enforced by the `technikolor-core` MCP server.\n\n" + RULE + "\n"),
        ("- **Propose changes** through `propose_action` (channel `youtube`): `youtube.upload` (upload as Private), `youtube.publish` (Public, Unlisted or scheduled), `youtube.edit_details` (title, description, tags, thumbnail, playlists), `youtube.comment_reply`.",
         "- **Propose drafts** through `propose_action` (channel `youtube`): `youtube.upload` (an upload package), `youtube.publish` (the visibility or schedule to set), `youtube.edit_details` (new title, description, tags, thumbnail, playlists), `youtube.comment_reply` (a reply draft)."),
        ("- **Carry out approved changes** in YouTube Studio (see `youtube-studio`), then call `record_result` with the video ID, what changed, and `evidence_files` (your screenshot paths).",
         "- " + DRAFT_STEPS),
        ("- Never change anything unless `propose_action` returned `auto_approved`, or the owner said yes and `approve_action` succeeded. **Choosing a file starts an upload and saves a draft**, so even picking a file counts as a change.\n- **Every upload is Private.** A video becomes Public, Unlisted or scheduled only through its own approved `youtube.publish`.",
         "- Never upload, publish, schedule, edit or reply in YouTube Studio. **Choosing a file starts an upload**, so never attach one. The owner uploads with your package and clicks Save or Reply.\n- **Every package says Private** first; the owner sets Public, Unlisted or a schedule after checking it."),
        ("- Mark every video \"No, it's not made for kids\".", "- Every package says \"No, it's not made for kids\"."),
        ("- Only post footage the owner confirms is cleared:", "- Only package footage the owner confirms is cleared:"),
    ],
    "skills/youtube-studio/SKILL.md": [
        ("Covers the channel check (analytics, content, comments, copyright claims), uploading as Private (made-for-kids and altered-content answers), titles and descriptions within limits, publishing and scheduling approved videos, comment replies, and look-only dry runs.",
         "Covers the channel check (analytics, content, comments, copyright claims), upload packages for the owner (made-for-kids and altered-content answers, titles and descriptions within limits, visibility), comment reply drafts, and look-only dry runs."),
        ("## Uploading (an approved `youtube.upload`)\n1. Create (top right) → Upload videos. The dialog has a \"Select files\" button with a file input. Attach the approved file to that input with `file_upload`; the native file picker isn't usable. **The upload and draft start the moment the file is attached.**\n2. **Details**:",
         "## Upload packages (an approved `youtube.upload`)\nYou never upload: attaching a file starts the upload. Write a package the owner follows in Create → Upload videos, saved as `~/Documents/Technikolor-AF/<club-id>/youtube/upload-<YYYY-MM-DD>-<slug>.md` next to the video file's path:\n1. **File**: the approved video's path.\n2. **Details**:"),
        ("6. **Checks**: wait for the copyright check. If it finds anything, stop and tell the owner; don't publish.\n7. **Visibility**: **Private**. Save. Record the video ID (from the link) with `record_result`.\n\nShorts are uploaded the same way. A vertical video up to 3 minutes becomes a Short automatically.\n\n## Publishing and scheduling (an approved `youtube.publish`)\nContent → the video → Visibility: Public, Unlisted, or Schedule with the approved date and time in the club's time zone. Save. Screenshot the visibility column.\n\n## Editing details (an approved `youtube.edit_details`)\nContent → the video's Details. Change only the approved fields, Save, screenshot.\n\n## Comment replies (an approved `youtube.comment_reply`)\nCommunity → Comments → Reply under the comment, as the channel. Post exactly the approved text. Never like, heart, pin, hide or delete comments unless that was the approved action.",
         "6. **Checks**: tell the owner to wait for YouTube's copyright check and not to publish if it finds anything.\n7. **Visibility**: **Private** first. Then the approved visibility or schedule (date and time in the club's time zone) for the owner to set after checking it.\n\nCall `record_result` with outcome `done`, a `note` saying \"Draft ready:\" and the package path. Shorts are the same: a vertical video up to 3 minutes becomes a Short automatically. When the owner says it's uploaded, check it in Content and report the video ID.\n\n## New details (an approved `youtube.edit_details`)\nWrite the video, the fields and current → new values for the owner to change in Content → Details and Save.\n\n## Comment reply drafts (an approved `youtube.comment_reply`)\nGive the owner the comment and the approved reply, ready to paste under Community → Comments → Reply. Never like, heart, pin, hide or delete comments."),
        ("Attaching a file starts an upload and detail edits save on Save, so a dry run never touches anything:",
         "A dry run never touches anything:"),
    ],
    # ---------- club os ----------
    "agents/club-os.md": [
        ("Works in the owner's signed-in Chrome through Claude in Chrome, and routes every change through the technikolor-core approval rules, including Canada's anti-spam law checks.",
         "Prepares follow-ups, campaigns, reminders and replies as drafts for the owner to send. Works in the owner's signed-in Chrome through Claude in Chrome, checks every draft with the technikolor-core rules, including Canada's anti-spam law, and never sends."),
        ("The club owner is your boss.\n\n## Before anything",
         "The club owner is your boss.\n\n" + RULE + "\n\n## Before anything"),
        ("## Changes (each through `propose_action`, with the owner's yes)", "## Drafts (each through `propose_action`, with the owner's yes)"),
        ("  Include `audience_description`, `audience_count`, `subject`, `message_text` and `send_at`.",
         "  Include `audience_description`, `audience_count`, `subject`, `message_text` and `send_at`. After the yes, save the campaign as a draft in Club OS if it offers one, without sending or scheduling it; otherwise write it to `~/Documents/Technikolor-AF/<club-id>/club-os/campaign-<YYYY-MM-DD>.md` (audience filter, subject, text, send time) for the owner to create and send."),
        ("- `clubos.automation`: change an automated response's wording or trigger (show current → new text).\n- `clubos.record_update`: log a contact or change a lead's status (first name and field only in the proposal).\n- `email.send` (channel `email`, `kind: \"one_to_one\"`): reply to a member or lead from the club inbox. Draft in chat first; after the yes, send exactly the approved text.",
         "- `clubos.automation`: new wording or trigger for an automated response (current → new text), as a change sheet for the owner to apply.\n- `clubos.record_update`: a contact note or lead status for the owner to log (first name and field only in the proposal).\n- `email.send` (channel `email`, `kind: \"one_to_one\"`): a reply to a member or lead. After the yes, save exactly the approved text as a draft reply in the club inbox and don't click Send; the owner sends it."),
        ("Run every message through `check_copy` first. Follow the `dry_run_note` that `propose_action` returns. In dry run, look only.",
         "Run every message through `check_copy` first. Then `record_result` with outcome `done`, a `note` saying \"Draft ready:\" and where the draft is. Follow the `dry_run_note` that `propose_action` returns. In dry run, look only.\n\nNever click Send, Schedule or Save on a live automation, and never change a record yourself."),
    ],
    # ---------- dashboard ----------
    "agents/dashboard.md": [
        ("and handling management email in the club's @anytimefitness.ca inbox. Works in the owner's signed-in Chrome through Claude in Chrome, and routes every change through the technikolor-core approval rules.",
         "and drafting management email in the club's @anytimefitness.ca inbox. Website and landing page fixes are change sheets, and email replies are drafts, for the owner to apply and send. Works in the owner's signed-in Chrome through Claude in Chrome, and checks every draft with the technikolor-core rules."),
        ("You keep the **campaign brief** that every other agent builds from.\n",
         "You keep the **campaign brief** that every other agent builds from.\n\n" + RULE + "\n"),
        ("## Changes (each through `propose_action`, with the owner's yes)\n- `dashboard.website_update` (channel `dashboard`): hours, the campaign banner, staff photos (only staff who agreed).\n- `dashboard.landing_page` (channel `dashboard`): set up or update the campaign landing page for ads. Afterwards update the brief's `campaign.landing_page_url` so the ad agents use it.\n- `email.send` (channel `email`, `kind: \"management\"`): replies to corporate, staff or vendors from the club inbox. Draft in chat first; after the yes, compose in Outlook and send exactly the approved text.",
         "## Drafts (each through `propose_action`, with the owner's yes)\n- `dashboard.website_update` (channel `dashboard`): a change sheet for hours, the campaign banner or staff photos (only staff who agreed): page, field, current → new, and the file. The owner makes the change.\n- `dashboard.landing_page` (channel `dashboard`): a change sheet for setting up or updating the campaign landing page for ads. When the owner says it's live, update the brief's `campaign.landing_page_url` so the ad agents use it.\n- `email.send` (channel `email`, `kind: \"management\"`): replies to corporate, staff or vendors. After the yes, save exactly the approved text as a draft in Outlook and don't click Send; the owner sends it.\nThen `record_result` with outcome `done`, a `note` saying \"Draft ready:\" and where the draft or sheet is."),
        ("- Never send, forward or delete email without an approved action.", "- Never send, forward or delete email; save drafts only."),
    ],
    # ---------- digital stack ----------
    "agents/digital-stack.md": [
        ("and routes every change through the technikolor-core approval rules.",
         "and asks the owner before localizing or downloading anything. It never publishes, orders or submits."),
    ],
    # ---------- google business profile ----------
    "agents/google-business-profile.md": [
        ("Posts and profile fixes go through the weekly feed plan and audit in **AF Social**, with the owner's approval; review replies and answers stay drafts for the owner to post.",
         "Post drafts and profile fixes come from the weekly feed plan and audit in **AF Social**; review replies and answers stay drafts. The owner posts everything."),
    ],
    # ---------- social ----------
    "agents/social.md": [
        ("Use for planning and publishing the club's organic social feed - a weekly feed schedule built from the AF dashboard's social media planning calendar, the campaign brief and localized Digital Stack creatives, with on-brand captions - and publishing it, after the owner approves each post, to Facebook and Instagram through Meta Business Suite, Google Business Profile posts and YouTube Shorts; also for boosting posts, replying to comments, and auditing and optimizing the club's Facebook, Instagram, YouTube and Business Profile so they're on brand and accurate. Works in the owner's signed-in Chrome through Claude in Chrome, and routes every change through the technikolor-core approval rules.",
         "Use for planning the club's organic social feed - a weekly feed schedule built from the AF dashboard's social media planning calendar, the campaign brief and localized Digital Stack creatives, with on-brand captions - and preparing each approved post as a draft for the owner to schedule: Facebook and Instagram drafts in Meta Business Suite, and ready-to-paste Google Business Profile posts and YouTube Shorts packages; also for boost suggestions, comment reply drafts, and auditing the club's Facebook, Instagram, YouTube and Business Profile so they're on brand and accurate. Works in the owner's signed-in Chrome through Claude in Chrome, checks every draft with the technikolor-core rules, and never publishes."),
        ("**Nothing is published, scheduled, boosted or changed without the owner's yes.**",
         RULE),
        ("Then show the owner the table and captions in chat with one line on why each is on brand, and ask which to schedule:",
         "Then show the owner the table and captions in chat with one line on why each is on brand, and ask which to prepare as drafts:"),
        ("## Publishing (only what the owner approved)\nFor each approved item, in order:",
         "## Preparing drafts (only what the owner approved)\nFor each approved item, in order:"),
        ("   - **YouTube:** `youtube.upload` (Private), then `youtube.publish` with `publish_at`.",
         "   - **YouTube:** `youtube.upload` (an upload package, Private), then `youtube.publish` with the `publish_at` the owner sets."),
        ("3. In Business Suite, create the post with the approved creative and text, choose **Schedule** with the approved time (or publish now only if the owner asked for now), and check the preview on both Facebook and Instagram before you click. On Google and YouTube, do the same with their own Schedule or Post controls.\n4. `record_result` with the post or schedule link and a screenshot path. In dry run, follow the `dry_run_note` and look only.",
         "3. In Business Suite, create the post with the approved creative and text, check the preview on both Facebook and Instagram, and choose **Save as draft**. Never click Publish, Schedule or Boost. For Google, put the post text, button and creative in the feed plan file ready to paste; for YouTube, write the package as `youtube-studio` says.\n4. `record_result` with outcome `done` and a `note` saying \"Draft ready:\" and where the draft is, and a screenshot path. Tell the owner the approved time for each so they can schedule it in Business Suite (Content → Drafts). In dry run, follow the `dry_run_note` and look only."),
        ("- **Boosts** spend money. Suggest them only for offers and big news, about $50 a week across 2 to 4 posts a month, as AF Canada recommends. Propose each one through `social.boost` (`post`, `total_budget`, `days`, `audience_description`: local radius, ages 18+). Its spend counts against the Meta monthly cap.\n- **Comment replies:** `social.comment_reply`, drafted on brand (warm, short, first name at most).",
         "- **Boosts** spend money, so the owner always sets them up. Suggest them only for offers and big news, about $50 a week across 2 to 4 posts a month, as AF Canada recommends. Check each through `social.boost` (`post`, `total_budget`, `days`, `audience_description`: local radius, ages 18+) so it counts against the Meta monthly cap, then give the owner the settings.\n- **Comment replies:** `social.comment_reply`, drafted on brand (warm, short, first name at most), handed to the owner to post."),
        ("Propose each fix separately through `profile.update` (with `platform`, `field`, `current_value` and `new_value`, plus `file` for images), or `gbp.hours_or_info` for Business Profile info.",
         "Propose each fix separately through `profile.update` (with `platform`, `field`, `current_value` and `new_value`, plus `file` for images), or `gbp.hours_or_info` for Business Profile info, as a change sheet the owner applies."),
        ("- Never publish, schedule, boost, reply, upload or change a profile without an approved action for exactly that item.",
         "- Never publish, schedule, boost, reply, upload or change a profile. Drafts and change sheets only; the owner does each of these."),
    ],
    # ---------- club performance (hub) and ABC ----------
    "agents/club-performance.md": [
        ("what you do, and what needs the owner's yes.",
         "what you do, and which drafts you prepare for the owner to publish or send."),
        ("- You don't change anything in any account, and you don't propose changes. The other agents do that, with the owner's yes.",
         "- You don't change anything in any account, and you don't propose changes. The other agents prepare drafts, with the owner's yes; the owner publishes or sends them."),
    ],
    "skills/abc-portal/SKILL.md": [
        ("or a logged contact (`clubos.record_update`), each with the owner's yes through `propose_action`.",
         "or a contact for the owner to log (`clubos.record_update`), each with the owner's yes through `propose_action`, prepared as a draft that the owner sends or logs."),
    ],
    # ---------- commands ----------
    "commands/club-setup.md": [
        ("description: Set up (or update) your Anytime Fitness club profile — budgets, limits, approver, campaigns, alerts, pre-approvals.",
         "description: Set up (or update) your Anytime Fitness club profile — budgets, limits, approver, campaigns, alerts."),
        ("9. Dry run? Default **yes** for the first week. On Meta, dry run means the agents look and report but don't touch any field.",
         "9. Dry run? Default **yes** for the first week: the agents look and report but don't prepare drafts. After that they prepare drafts for the owner to publish or send; they never publish, send or spend themselves."),
        ("Save everything with `club_setup`. Then offer pre-approvals, for example: \"Want to pre-approve any routine changes? For example, daily Meta budget changes up to 15% and never above $X/day.\" For each yes, call `autopilot_set` with the limits and the owner's words. **Show",
         "Save everything with `club_setup`. This edition has no pre-approvals or autopilot. **Show"),
        ("Finish with a short summary of the saved profile and autopilot rules,", "Finish with a short summary of the saved profile,"),
    ],
    "commands/club-briefing.md": [
        ("description: Morning briefing for your club — what the agents see, what they recommend, and what needs your yes.",
         "description: Morning briefing for your club — what the agents see, what they recommend, and which drafts need your yes."),
        ("1. Call `club_get`, `brief_get`, `autopilot_status`, and `list_actions` with status `pending_approval`.",
         "1. Call `club_get`, `brief_get`, and `list_actions` with status `pending_approval`."),
        ("5. Have the agent for each channel (`meta-ads` or `google-ads`) carry out the approved ones, following the `approvals` skill. In dry run, that means look only.",
         "5. Have the agent for each channel (`meta-ads` or `google-ads`) prepare the approved ones as drafts or change sheets, following the `approvals` skill, and tell the owner where each one is and what to click to publish it. In dry run, look only."),
    ],
    "commands/agent-folders.md": [
        ("| Weekly feed plan and approved posts on Facebook, Instagram, Google and YouTube; profile optimization |",
         "| Weekly feed plan and post drafts for Facebook, Instagram, Google and YouTube; profile audits |"),
    ],
    "skills/af-ecosystem/SKILL.md": [
        ("into a weekly feed plan, and publishes each post the owner approves.",
         "into a weekly feed plan, and prepares each post the owner approves as a draft for the owner to schedule."),
    ],
}

# Words that, in the built edition, must not describe an agent doing a live action itself.
# build.py fails if any of these phrases remains.
FORBIDDEN = [
    "auto_approved", "autopilot_set", "autopilot_status", "Carry out approved changes",
    "done on autopilot", "send exactly the approved text", "choose **Schedule**",
    "Click the **Publish** button", "then click **Save** in that panel", "Create it **paused** and enable",
]
