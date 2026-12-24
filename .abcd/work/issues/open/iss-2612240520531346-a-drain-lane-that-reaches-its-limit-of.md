---
schema_version: 1
id: "iss-2612240520531346"
slug: "a-drain-lane-that-reaches-its-limit-of"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/validate.go"
remedy: "In `validate.go`, ask `lane.pastRecords()` before `lane.capRoundBefore(*cur)`. That is enough: a preflight fix opens only after the records commit is made, and a merge before that commit keeps the older sentence. Tests: at the cap with a small finding filed, then a preflight fix whose round fails, the hand-back names the records commit and no merge (seen to fail first); a failed round over a merge before the records commit still names the merge."
---

A drain lane that reaches its limit of fix rounds can still land, with its small findings filed as issues. If its preflight then fails, a fix is made and a new round reads it. When that round does not pass, the hand-back says that the landing's sync opened the round over a merged default branch. No branch was merged. The lane goes back to a person either way, with the right verdicts and findings, and nothing is pushed. Only this explanation is wrong, and it sends the reader looking for a merge. A preflight fix is stored in the list of syncs. `capRoundBefore` counts every entry there, and is asked before `pastRecords`, which has the right sentence. The present test of this case has no earlier failed round and does not check the words. Rare. Found by reading the code; it was not run.
