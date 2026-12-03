---
schema_version: 1
id: "iss-2612022218233502"
slug: "a-release-cut-s-docs-reviews-run-after"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "release-cut-v0.18.0"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/protocol.go"
remedy: "key the docs-currency and cross-check receipts to what was reviewed (each page's and the changelog payload's digest) rather than the roll commit's sha, accept a pre-run review whose pages are unchanged, and let launch ship take a reviewed changelog payload before the roll, so the roll happens once; this changes the documented rule at protocol.go:65-69 that keys a receipt to the release commit, so the protocol's text and its tests change with it"
resolution: "Fixed by carrying receipts: abcd launch receipts --carry <sha> moves each required gate's receipt to HEAD when no path that gate reads changed since its reviewer read it, and names the changed paths otherwise, so a fix re-runs only the review it touched; the receipts protocol runs both reviews before the roll, reading the composed changelog payload, so the roll happens once (dcn-2612022235231317)."
impact: additive
---

A release cut's docs reviews run after the release commit is rolled and their receipts are keyed to that commit's sha (internal/core/release/protocol.go:65-69), so every fix a review asks for re-rolls the commit and orphans every receipt, and the reviews run again. The v0.18.0 cut rolled its release commit four times in 72 minutes, and its docs reviews and rolls took 04:07 to 06:58.

iss-2611060603323399 is the narrower case of this one: the changelog's prose judged only after the roll. A fix that takes a reviewed payload before the roll resolves both.
