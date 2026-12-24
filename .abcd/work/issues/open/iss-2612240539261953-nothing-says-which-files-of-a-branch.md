---
schema_version: 1
id: "iss-2612240539261953"
slug: "nothing-says-which-files-of-a-branch"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eighth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/peers.go"
remedy: "Let `abcd peers` take a branch and list its files that somebody else holds and those nobody has reserved. The list at a landing is iss-2612231149582472's; build both on one comparison. A test holds one file of a branch from a second copy and reads it in the list, and reads a file nobody holds in the other."
refines: [iss-2612231149582472]
---

Nothing says which files of a branch others have reserved, or which nobody has. `abcd peers --list` gives every reservation with its files and compares none of them with a branch. On 24 December 2026 the comparison was made with a script written for it, about 5 minutes (estimate), and showed two more files held from outside the checkout; without it the clash would have shown at the merge. In a second case a plan that named whole folders could not be reserved, because they took in three documentation pages that someone else held, and it was narrowed to exact files by hand. Any project that uses reservations has the same.
