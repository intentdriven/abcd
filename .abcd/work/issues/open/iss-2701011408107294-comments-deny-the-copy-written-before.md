---
schema_version: 1
id: "iss-2701011408107294"
slug: "comments-deny-the-copy-written-before"
severity: "nitpick"
category: "inconsistency"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Say in both comments that the private copy is written first, and why; a comment-only change needs no new test."
---

A start of abcd drain --drive writes its private copy of abcd before it has checked its preconditions, taken the lock of the checkout or asked for consent (internal/surface/cli/drain_drive.go:879). Comments further down say that the lock is held from before the drive writes anything and that only a yes writes anything (lines 1031 and 1199). A builder who trusts them would take a declined or refused start to leave the disk as it was.
