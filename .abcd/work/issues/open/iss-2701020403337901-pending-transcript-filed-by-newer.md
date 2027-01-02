---
schema_version: 1
id: "iss-2701020403337901"
slug: "pending-transcript-filed-by-newer"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/pending.go"
remedy: "Tie the two files together by content: the sidecar records a hash of the transcript it was written for, and a pair that disagrees is held as unplaced, both when listed and when rechecked under the lock. Test first that new metadata left beside an old transcript by a failed write places nothing."
---

Where one session ends twice before its transcript is placed, the first transcript can be filed as if it were the second. Say the session ends in folder X: the pending folder then holds its transcript and a sidecar recording X. It is taken up again and closed once more, this time in folder Y. StagePending (internal/core/history/pending.go) replaces the two files one after the other, sidecar before transcript. A full disk at the second write, or an interruption between the writes, leaves a sidecar naming Y next to the transcript from X. Placement at the next start judges the pair sound, because stillListed looks at nothing but the staging time, and the listing took that time from this very sidecar. The old text therefore goes to the store of whatever repository Y belongs to; if Y belongs to none, the pending copy is deleted. Either way the first part of the session ends up somewhere it does not belong, or leaves the pending folder for good. The host still has its own transcript file, untouched. Read in the code, not run.
