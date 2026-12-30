---
schema_version: 1
id: "iss-2612230851438344"
slug: "when-git-worktree-remove-fails-part-way"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/prune.go"
remedy: "After a failed removal, ask git whether it still lists the path, as listed (worktree.go) does, but count it gone only when the listing was read: listed also answers false on an error. Then report it as partly removed, not kept, keep the ignored list and say to delete the remainder at that path by hand. The sweep's line (apply.go) says the same and still counts a failure. Test: a read-only folder holding a file inside an ignored folder."
---

When git worktree remove fails part-way, abcd says the worktree is kept and that git refused the removal, although git may already have deleted some of its files and unregistered it. The row also drops the list of ignored files, so the person may believe a local file such as .env is still there. reclaim (prune.go) reads every error from the removal as a refusal and does not ask git whether it still lists the worktree; sweep repeats that it is kept. The failure itself is not silent: the row carries git's first line, the sweep returns an error, and later runs still name the folder, but no abcd command can clear it. It needs a delete that fails partway, such as a read-only folder inside an ignored one. git's behaviour after such a failure is taken from knowledge of its source; nothing was removed or tried.

Added 30 December 2026. Two places still have this fault: the store's prune (`internal/core/ahoy/worktree/prune.go`, where `reclaim` takes any error from `removeWorktree` as a refusal) and the sweep (`internal/core/sweep/apply.go`, where `remove` reports such a row as kept). Since iss-2611281623098395 the sweep abcd runs on its own, and only it, draws a dry run before the removal and holds its list at the point of failure, so it can name what may be gone without a new read. The build loop's own removals (a hand-back, a landing and a person's discard) now do that: they draw the removal again after git fails, and where it differs they say that files may be gone and name the list.
