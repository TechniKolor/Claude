---
name: youtube-studio
description: How to work in YouTube Studio for an Anytime Fitness club through Claude in Chrome. Covers the channel check (analytics, content, comments, copyright claims), upload packages for the owner (made-for-kids and altered-content answers, titles and descriptions within limits, visibility), comment reply drafts, and look-only dry runs.
---

# Working in YouTube Studio

The channel is in the club profile under `accounts.youtube_channel`. Titles, descriptions and replies follow the profile's `language` and `province`: Québec clubs get French, other provinces English. Offers carry the disclaimer ("Conditions apply." / "Des conditions s'appliquent.").

## Getting to the channel
Open `https://studio.youtube.com`. Check the channel name and avatar at the top left. If the account has several channels, use the avatar menu → "Switch account" to pick the club's. A personal channel or another club's channel means the wrong account: stop.

## Channel check (read-only)
1. **Dashboard**: latest video performance, channel analytics summary (subscribers, views and watch time for the last 28 days).
2. **Analytics** (left menu): the Overview tab for the last 28 days against the previous 28: views, watch time, subscribers gained, top content. The Audience tab: share of viewers in Canada and in the club's city if shown.
3. **Content** (left menu): Videos, Shorts and Live tabs. For each recent item: visibility, restrictions (copyright claims, "Made for kids", age restriction), views, comments. List anything Private or Draft that looks unfinished, and any **copyright claim or strike**. A claim can block or monetize the video for someone else; report it first.
4. **Comments** (Community → Comments). Unanswered comments from the last 30 days, and anything in "Held for review". Draft replies in chat; don't post them.
5. Report in the club's language: what grew, what dropped, videos with problems, comments waiting, and suggested next videos (franchise campaigns from Digital Stack that have video, club tours, class highlights).

## Upload packages (an approved `youtube.upload`)
You never upload: attaching a file starts the upload. Write a package the owner follows in Create → Upload videos, saved as `~/Documents/Technikolor-AF/<club-id>/youtube/upload-<YYYY-MM-DD>-<slug>.md` next to the video file's path:
1. **File**: the approved video's path.
2. **Details**: title (100 characters max) and description (5000 max), both as approved and checked with `check_copy`. Add the club's address, hours and the AF landing page link (`?location_id=<af_location_id>`) to the description unless the owner said otherwise. Thumbnail and playlist if approved.
3. **Audience**: "No, it's not made for kids". Leave age restriction off.
4. **Altered content** ("Show more"): "Yes" only if the video has realistic AI-generated or altered people, places or events. Otherwise "No". Ask the owner if you don't know.
5. **Video elements**: skip unless approved.
6. **Checks**: tell the owner to wait for YouTube's copyright check and not to publish if it finds anything.
7. **Visibility**: **Private** first. Then the approved visibility or schedule (date and time in the club's time zone) for the owner to set after checking it.

Call `record_result` with outcome `done`, a `note` saying "Draft ready:" and the package path. Shorts are the same: a vertical video up to 3 minutes becomes a Short automatically. When the owner says it's uploaded, check it in Content and report the video ID.

## New details (an approved `youtube.edit_details`)
Write the video, the fields and current → new values for the owner to change in Content → Details and Save.

## Comment reply drafts (an approved `youtube.comment_reply`)
Give the owner the comment and the approved reply, ready to paste under Community → Comments → Reply. Never like, heart, pin, hide or delete comments.

## Dry run (look only)
A dry run never touches anything:
- Open the view, read the current values, and find the exact control that would change.
- Screenshot, then call `record_result` with outcome `dry_run`.

## Stop and ask when
- A login, password, 2FA or "verify it's you" screen appears.
- YouTube shows new terms, a policy warning, a copyright claim or a strike.
- The channel on screen isn't the club's.
- The page layout doesn't match these notes.
