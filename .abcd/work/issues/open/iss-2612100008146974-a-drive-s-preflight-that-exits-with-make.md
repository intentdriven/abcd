---
schema_version: 1
id: "iss-2612100008146974"
slug: "a-drive-s-preflight-that-exits-with-make"
severity: "minor"
category: "tech-debt"
source: "user-observation"
found_during: "landfix-1209 second ruthless review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Per dcn-2612131700356577 (make collapses every recipe's status to 2, so the reason travels in a file): for each run the drive creates an empty notes file in the preflight's per-run Go directory (runner.MakePreflightGo) and names it in an environment variable; scripts/preflight-receipt.sh finding the tree moved and cmd/merge-check refusing each append a fixed code line when it is set; testreuse (unit and race lines), cmd/precheck-audits (its audit runs, beside the clock) and gittest.Env (every child a test starts with it) strip the variable. In preflightRunError, behind its guard for a run the drive ended itself, the gate's closing line, any line in that file, an unreadable file, make's own no-rule line whose missing target is the started target itself (not one it needs), and a make, or the outer gate itself, ended by any signal (exit 128+N, or an end with no exit status) all go to the stuck check with one and the same fixed reason, replacing gateGaveUpReason, the detail to the drive's log; a signal-killed child under make stays a failing check, and abcd's exit codes stay as they are. Give implement step --preflight-failed an optional --lane <lane-id> (default the current lane), pass the drive's own lane to NotePreflightFailed, and refuse a named lane not at an unpushed records commit, naming it."
---

A drive's preflight that exits with make's failure status opens a fix round at the landing even when the failure is no failing check: a recipe's child killed for memory, a receipt check over a tree that moved under it, a merge check that refuses, and a repository with no preflight target all exit 2 like a failing test. Only a load or race gate whose closing line is among the output's last is told apart. Each such event spends one of a lane's two fix rounds on a head whose content did not fail, and two of them hand the lane back as if its preflight failed twice. Separately, implement step --preflight-failed names no lane: the note goes to the run's current lane, the first not yet done, so a later lane at its receipt wait cannot take a note until the lanes before it are done or discarded; the refusal now names the lane it judged.

Added 23 December 2026: a gate inside make that refuses for the disk and fails its recipe exits 2 with neither gate mark, so it belongs on this list; iss-2612231831480238 names the wait. So does a disk that fills during a test stage and has room again at its end, as a drive met on 21 November; today that opens a fix round.

## Note, 25 December 2026

Asked for as well: the report of a failed run names signs that the machine failed, not the code (no space left, a file missing under Go's cache, a process killed for memory), for a drive and for `implement load`; iss-2612231534317664 covers the lost cache alone. Test, failing first: a run whose output holds each sign names it in the report, and a failing test with none of them names none.
