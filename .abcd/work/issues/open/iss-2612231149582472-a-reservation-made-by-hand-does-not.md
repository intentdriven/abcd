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

## Figures 2026-12-23, evening

Moving a reservation of a finished branch to the next worktree took about 75 seconds each time, a new reservation about 10; four moves cost 5 minutes (measured). Where the minute goes was not traced. A move takes the paths anew, so a script reads the recorded ones and passes them on. Asked for: a move keeps the recorded paths, as a renewal does.

The listing also does not show the pull request that will free the files. A hold on two pages was moved to the next day at 16:15, which read as a day's delay, although its holder had just opened the pull request that frees them as soon as it merges (about 2 minutes to find out, measured). The listing shows the new end and the stage. Asked for: the reservation carries the pull request's number once its work is landing, and `abcd peers --list` shows it.

## Note, 24 December 2026

Seen again: a reservation made by hand missed four files its branch changed, and still named an earlier worktree. This was found by comparing the two lists by hand. At 709476a3e1 neither `abcd reserve` nor `abcd reserve --renew` reads what the branch changes: the footprint is the one given or already recorded (`internal/core/claim`, `internal/surface/cli/reserve.go`), and only the build loop widens its own holds to what its lanes change (`internal/core/implement/loop/widen.go`). A renewal from another worktree leaves the reservation with the worktree that took it, as the command's help says, so the earlier name stays. Asked for as well: when a reservation is made or renewed for a branch that already has commits, the answer names each file changed since the merge base with the default branch that the footprint does not cover, as a notice and not a refusal. The comparison is not a two-dot difference against the default branch (see iss-2611011010445156). On a renewal from another worktree, the branch compared is that of the worktree holding the reservation, not of the worktree the command runs in.
