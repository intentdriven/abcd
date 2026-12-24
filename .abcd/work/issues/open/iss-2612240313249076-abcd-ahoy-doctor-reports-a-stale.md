---
schema_version: 1
id: "iss-2612240313249076"
slug: "abcd-ahoy-doctor-reports-a-stale"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/apply.go"
remedy: "Compare and store the main checkout's path, with links resolved, in both `auditGaps` and `registerRepo`. Raise the gap in detection too, as an optional one the install closes, so an unchanged repository still writes nothing. Where the registered path still holds a checkout of the same repository, report no gap and leave the entry alone. Tests, seen failing first: register, rename the folder, see the gap, install, and expect it gone and the new name listed; doctor in a linked worktree and in a subfolder of a registered repository reports no such gap; an install in a linked worktree keeps the main checkout's path; a second clone beside the registered one reports no gap, and its install does not change the entry."
---

`abcd ahoy doctor` reports a stale registered path that no install clears, also in worktrees and subfolders. After a registered repository is moved or renamed, `abcd ahoy doctor` counts the gap `history.path_stale`, marks it resolvable and says that `ahoy install` refreshes the path. It does not: only doctor looks for this gap, so the install finds nothing to do, answers `already_up_to_date`, and the gap stays. `abcd ahoy worktree list --all` keeps the old name. The same gap appears with nothing moved, in a linked worktree, a second clone or a subfolder, because `auditGaps` compares the registered path with the folder the command was started in. An install in a linked worktree that registers for another reason stores the worktree's path, and then the main checkout reads as stale. No action depends on the path today; the uninstall receipt proposed in iss-2612231919565384 would. First release: v0.1.0. Found by reading; nothing was run.
