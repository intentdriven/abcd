---
schema_version: 1
id: "iss-2612280327277384"
slug: "loop-note-says-hands-back-where-it"
severity: "nitpick"
category: "bug"
source: "user-observation"
found_during: "review of v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/queue.go"
remedy: "Say in the note and the comments that the loop stops for a person."
resolution: "The note, the two comments and the comments and test names on a stuck entry past its bound say the loop stops for, or refuses for, a person."
impact: fix
---

The implement loop says it hands back a lane whose pull request's entry stays UNMERGEABLE in the merge queue after three tries, and it records no hand-back: the step refuses for a person, and a drain reads the lane as waiting. Two comments in the same file say the same of this bound and of the re-arm bound, and comments elsewhere in the package and its tests say a stuck entry past its bound is handed back.
