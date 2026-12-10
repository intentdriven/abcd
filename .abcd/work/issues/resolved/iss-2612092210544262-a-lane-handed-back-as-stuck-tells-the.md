---
schema_version: 1
id: "iss-2612092210544262"
slug: "a-lane-handed-back-as-stuck-tells-the"
severity: "major"
category: "ux"
source: "user-observation"
found_during: "drive screen review 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/driveevent.go"
remedy: "Give a stuck or closed hand-back an ask of its own that names the stopping stage and refusal in the drive's words (for example: the preflight failed 3 times at land; look at the run's log), keep the full summary as the event's Full so the log holds the reason and the discard command, and show the run's Command beside the ask in the opened run; a test drives a stuck hand-back whose home names a host verb and asserts the log line carries the reason."
resolution: "a drive now says a lane handed back as stuck or closed in its own words, from the lane's record (for a failing preflight: the count, the stage, the last exit status, the head and that each failure's output is in the drive's log), reading its last refusal only where the hand-back was made from it, and asks in one of a fixed set of drive asks how it stopped and the person's acts: finish its work by hand in the kept worktree and branch, change the issue's record so a drain opens a new lane, or discard the run; the discard command stays the event's host detail and the run's record (dcn-2612092250406197)"
impact: fix
---

A lane handed back as stuck tells the person neither what stopped it nor what to do. The stuck hand-back routes as RouteHome (internal/core/implement/loop/drain.go:2618-2622), and handBackAsk gives every RouteHome the one ask "a decision, where it belongs" (internal/core/implement/loop/driveevent.go:485-486, 500), so the opened run and the yours list read that a decision is owed somewhere unnamed, when the lane stopped on a mechanical failure. The reason does not reach the screen or the log either: the stuck hand-back's home names `abcd implement step --run <run> --discard <lane>` (internal/core/implement/loop/stuck.go:317-319), a host session's command, so sayMove replaces the whole summary with hostReason and sets no Full (internal/core/implement/loop/terminal.go:2680-2686), and the drive log keeps only "(lane, stuck): a reason written for a host session". On 2026-12-09 run-2612091013019824 (iss-2610262031080269) was handed back at 21:51:31Z after its preflight failed three times in the drive's own checkout; the drive's log records each of the three preflight failures as it happened, but the hand-back line names none of them as its reason, the screen shows only the unnamed decision, and the next lane had already opened.
