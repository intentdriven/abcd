---
schema_version: 1
id: "iss-2612301001001944"
slug: "raw-mode-comment-misses-the-relay"
severity: "nitpick"
category: "documentation"
source: "user-observation"
found_during: "review of the session terminal"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/term/raw.go"
remedy: "Name the relay in that comment, with why it does not use RawSession."
---

The comment on RawSession says that it and KeySession are the only place abcd touches termios; the fenced session's relay enters raw mode and restores it itself, so a reader who trusts the comment misses a third place.
