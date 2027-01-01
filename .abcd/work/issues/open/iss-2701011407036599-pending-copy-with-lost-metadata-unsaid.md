---
schema_version: 1
id: "iss-2701011407036599"
slug: "pending-copy-with-lost-metadata-unsaid"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/pending.go"
remedy: "Have stillListed tell a newer sidecar from an unreadable one and report the second as unplaced with its reason; test first that removing the sidecar between the listing and the lock puts the session in Unplaced."
---

If the metadata of a pending transcript disappears or stops parsing after the start-up pass has listed it and before the pass takes the session lock, that pass says nothing of the transcript. stillListed answers no for any sidecar it cannot read, and PlacePending takes that no for a newer copy and skips it without a word (internal/core/history/pending.go:333-353 and 370-375). The raw, unredacted copy stays pending and the person hears of it only at the next start.
