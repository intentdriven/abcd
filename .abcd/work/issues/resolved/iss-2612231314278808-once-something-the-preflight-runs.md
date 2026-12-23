---
schema_version: 1
id: "iss-2612231314278808"
slug: "once-something-the-preflight-runs"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_tools.go"
remedy: "Have `driveTools.check` mark a difference as suspected when it returns a `*runner.ToolChangedError`. At the next `beforeStage`, compare again, taking PATH from `runner.PreflightEnv(p, \"\")` as `holdForMove` does. If it still differs, set `stop`, so the drive ends, naming the change; if it agrees, clear the mark and go on. Do not end at the first refusal: a name present only for a moment, such as an installer's temporary file, clears on the retry 30 seconds later, and ending at once would lose the night for it. Ending after the second look loses nothing paid for: the lane keeps its commits and reviews, and the next drive takes a new reading and lands it. Correct the `commands/drain.md` sentence that says every later lane is refused. Test: two eligible issues, and a file added to a PATH directory after the first implementer: no second lane opens, the first is not handed back, and the end names the directory. Second test: the file is removed before the second look, and the lane lands."
resolution: "A tool or folder that changed during abcd drain --drive no longer refuses every later lane. After a preflight refused over such a change, the drive compares again before its next step. If it still differs, the drive ends and names what changed and where, with the lane kept at its landing for the next drive. If the change is gone, the drive runs the preflight again."
impact: fix
resolved_by:
  commit: "c1b61ad879"
---

Once something the preflight runs changes during `abcd drain --drive`, no preflight can pass, yet the drive builds and reviews each later lane and hands it back stuck. The drive reads once, at its start: the names in every absolute directory on the preflight's PATH; the path, link target, size, mode and sha256 of 47 named programs (`PreflightPrograms`); and the whole Go root. Its own binary is left out. So any new or removed name in a PATH directory counts, while a program outside the list replaced under the same name does not. `driveTools.check` (`internal/surface/cli/drain_drive_tools.go`) only returns the difference, never setting the `stop` that ends the drive, unlike `holdForMove`. Three refusals hand a lane back; the next spends about five agent runs, by the drive's estimate, for nothing. Another session's install that adds a name is enough. No real case was found in this account's drive logs. The older iss-2611070736543143 (open, major) is another fault, about programs held at each stage (`internal/core/runner/wall.go`). By the product thinker's 15 November ruling, a drive stops on such a change until new binaries can be accepted; this stop follows that and goes with it. Older than the commits of 7 to 20 December; out since v0.18.2. Read in the code; no test was run.
