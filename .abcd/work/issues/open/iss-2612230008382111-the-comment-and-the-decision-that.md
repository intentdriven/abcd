---
schema_version: 1
id: "iss-2612230008382111"
slug: "the-comment-and-the-decision-that"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drivescreen/region.go"
remedy: "Correct the comment in drivescreen/region.go and record the ten-a-second pace in a decision that supersedes the old one. If the bytes ever matter, stop redrawing at the spinner's pace in views that draw no spinner, such as the help and the log."
---

The comment and the decision that describe how often the drive's board is redrawn are out of date. The board is redrawn ten times a second while a lane works, which 49904c610a chose on purpose, but dcn-2612030413190024 still says five. A comment in region.go says only changed rows are written, but every row is written each time to turn one spinner. Each frame is about 0.4 to 1.2 KB, so it costs little except over a slow connection.
