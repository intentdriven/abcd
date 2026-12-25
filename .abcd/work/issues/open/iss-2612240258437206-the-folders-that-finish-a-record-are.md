---
schema_version: 1
id: "iss-2612240258437206"
slug: "the-folders-that-finish-a-record-are"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/remote.go"
remedy: "Keep one exported list of finishing folders and let the claim, sweep and lint packages read it. In `forge.go`, count a finished check run as passed only when `passingConclusions` in `internal/core/landing/land.go` holds its result. A commit status has a state and no result, so keep reading its state as today. Tests, seen to fail first: a finished check with the result `stale` does not read as passing, and a made-up finishing folder is known to all three packages."
---

The folders that finish a record are listed three times with no test, and the stop check passes a stale check. Two small faults in lists kept by hand. First, the folders in which a record is finished (`resolved`, `wontfix`, `shipped`, `superseded`) stand in `terminalFolders` in both `internal/core/claim/remote.go` and `internal/core/reservesweep/sweep.go`. `contextTerminalBuckets` in `internal/core/lint/contextcurrency.go` holds them again and adds closed specifications. They agree today, but no test compares them. A folder added to one would be missed in the others without a word: a reservation could stay after its record is finished. Second, `checks()` in `internal/core/autonomy/forge.go` counts every finished check result it does not name as passed, `stale` among them. GitHub gives `stale` to a check left unfinished for more than 14 days. The stop check then says nothing about it. Nothing lands because of it: `abcd land` accepts only success, neutral and skipped. Found by reading.
