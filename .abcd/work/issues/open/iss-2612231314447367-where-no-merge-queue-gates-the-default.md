---
schema_version: 1
id: "iss-2612231314447367"
slug: "where-no-merge-queue-gates-the-default"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/land.go"
remedy: "Add `state` to `PRStateQuery`. With no queue: `MERGED` reports that the forge merged it at once, and where no check is required, says that none gates the branch; armed keeps today's note; neither, with `isInMergeQueue` true, says that it waits in a merge queue the ruleset mirror does not show (see iss-2610150656282243); otherwise it says it is not armed and not merged, so look at it. Before arming, when the merge state is `UNSTABLE`, name the running or failed checks that are not required. Whether to wait for them is a separate decision. Correct `commands/land.md`. Test, in `land_test.go`: no queue, an `UNSTABLE` view, then `MERGED` with no arming: the note says merged and not `once its required checks pass`."
---

Where no merge queue gates the default branch, `abcd land` says the forge merges the pull request once its required checks pass, even when it has most likely merged it already. `internal/core/landing/land.go` runs `gh pr merge --auto`, then `confirmView` compares only the head commit, and the note is fixed. A pull request that can merge at once cannot be armed, as abcd's own re-arm code records (`internal/core/claim/withdraw.go`). So the person may wait for checks that decide nothing, and a check that is not required may fail on what is already merged. They had approved the merge. How sure: that the note is wrong for a ready pull request follows from abcd's own code; that the forge client merges it at once is known from its source and was not tried. `commands/land.md` says the same as the note. Older than the commits of 7 to 20 December; out since v0.16.0. Read in the code; no test was run.

Added 24 December 2026: gh's source (v2.108.0) confirms it: when the merge state is `CLEAN`, `HAS_HOOKS` or `UNSTABLE`, gh drops `--auto` and merges at once, even where the repository has auto-merge switched off. `commands/land.md` says such a repository is left unarmed (wrong too). The build loop arms the same way (`armLane`), so under `auto` a lane can merge while checks nobody requires still run. Repair both with their pages.
