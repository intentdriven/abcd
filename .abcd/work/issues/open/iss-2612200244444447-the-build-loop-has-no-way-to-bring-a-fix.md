---
schema_version: 1
id: "iss-2612200244444447"
slug: "the-build-loop-has-no-way-to-bring-a-fix"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "Let the land stage (or a flag on implement step) sync the lane with the default branch when the default branch has moved since the lane base, as the sibling sync already does, opening a fresh validation round over the merge head, without first requiring a failed preflight."
---

The build loop has no way to bring a fix from the default branch into a lane that has already passed validation, other than letting the lane preflight fail and opening a fix round. On 20 Dec a lane (run-2612190544023730 lane-3) was cut before a test-hang fix reached main (iss-2612191745133406, PR #2187). Its preflight could only fail on that hang. A merge of main by hand is refused at landing because the head is no longer the judged head (land.go landPrepare), and the loop own sync runs only when a sibling lane of the same run has landed. So the only route was a full preflight run known to fail (about an hour), then implement step --preflight-failed, a fix round whose implementer merges main, and a fresh validation round.
