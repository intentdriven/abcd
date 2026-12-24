---
schema_version: 1
id: "iss-2612230903204068"
slug: "abcd-launch-pin-renders-the-archive-from"
severity: "minor"
category: "security"
source: "review-followup"
found_during: "review of the owed catalogue pin line"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/pin.go"
remedy: "Refuse, before anything is rendered, fetched or written, a release tag that is not on the line the command is run from."
resolution: "abcd launch pin now checks that the release's tag is on the line it is run from, and refuses otherwise before anything is rendered, fetched or written."
impact: fix
---

abcd launch pin did not check that the release's tag is on the line it is run from. Now it does.
