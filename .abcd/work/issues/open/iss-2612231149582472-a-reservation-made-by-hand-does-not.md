---
schema_version: 1
id: "iss-2612231149582472"
slug: "a-reservation-made-by-hand-does-not"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/claim.go"
remedy: "Let reserve --renew take the footprint from the branch's own changes (--from-branch), and have land name every changed file that another live reservation holds."
---

A reservation made by hand does not follow what the branch changes. It keeps the paths named when it was made, and nothing says when the branch later changes a file that someone else has reserved. On 23 December 2026 two files a growing branch changed were held by another account; this was found by hand and a test was moved to stay clear. The correction then listed every file of the branch, which held up the other account's finished fix for about 15 minutes although the two changes to the shared file were 2,000 lines apart (measured from the note and the reservation), and cost one more commit and one more pair of reviews. A script listed the branch's files for the reservation. iss-2611101316537446 (resolved) widens the hold for the build loop's own runs only; iss-2610280032429024 would derive a footprint from a branch diff to fit the size cap; iss-2611101317242315 is about renewal repeating the paths. Any project where more than one session or person works by hand has the same.
