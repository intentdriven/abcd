---
schema_version: 1
id: "iss-2612230849074062"
slug: "a-pull-request-that-merges-at-the-wrong"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "When the forge answers MERGED, fetch and test once more with landing.Landed, retire the lane if it is now on the default branch, and refuse only if it is still missing. Make this together with the fix for iss-2610150827113191, which changes the same check. Test: a fake forge that merges as it is asked for the state."
---

A pull request that merges at the wrong moment is reported as squashed or rebased away, and the person is told to remove the lane's worktree and branch by hand. landMerged (land.go) fetches and tests whether the head is on the default branch, then asks the forge for the pull request's state. A merge that lands between the two is reported MERGED while the earlier test said no, and no second fetch is made. The head is in fact on the default branch, so following the advice loses no commit, and the next step retires the lane by itself. abcd implement step and abcd build show this refusal; a drain discards it. It needs the merge to fall inside one short window, so it is rare. It was read in the code and not seen to happen. Related record: iss-2610150827113191, where a real squash or rebase merge is refused by the same check.
