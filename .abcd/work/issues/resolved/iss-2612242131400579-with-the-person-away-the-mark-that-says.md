---
schema_version: 1
id: "iss-2612242131400579"
slug: "with-the-person-away-the-mark-that-says"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/session_state.go"
remedy: "Forget the given-whole mark when the session start hook reports a compaction and when the away record the state was written under has changed, so the next hold gives the whole text; a test drives each and finds it."
resolution: "The mark of a set given whole is forgotten when the session start hook reports a compaction, and when the away record is another, so the next hold gives the whole text again"
impact: fix
---

With the person away, the mark that says a set of owed work was given whole lasts as long as the session state file: it outlives a compaction of the conversation and a new away record. A session that no longer holds the whole text is then held with the short one for a set that has not moved, without the reading notes, the one naming a possible peer branch among them.
