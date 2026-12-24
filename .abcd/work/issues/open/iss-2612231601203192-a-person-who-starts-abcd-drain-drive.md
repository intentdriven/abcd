---
schema_version: 1
id: "iss-2612231601203192"
slug: "a-person-who-starts-abcd-drain-drive"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_yours.go"
remedy: "For every drive start: at the first write, read the standing list with `readDriveYours`, keep each entry whose record is still in `open/` and which this drive's model does not hold, empty its `Command`, and write this drive's entries first. Drop an issue that became an intent draft. An unreadable list counts as none, and the log says so. Change the page's sentence and the comment of `keepYours`. Test, in place of the last case of `TestAnEventThatMakesAnIssueYoursWritesTheYoursFileWhole`: two listed open issues, a new screen and a third hand-back give three entries with no `command`; resolve one, hand back a fourth, and the resolved one is gone. See it fail first."
---

A person who starts `abcd drain --drive` again, or whose drive moves itself to a new release, stops seeing earlier hand-backs in `abcd implement status` under `yours, to decide or to fix:` once the new process hands one back. `keepYours` in `drain_drive_yours.go` writes the list whole from this process's own model, and a new process starts empty. Replacing the list at the next drive is on the page (`commands/drain.md`) and pinned by a test. That did not weigh that the same drain goes on: a drive that takes a new release carries its counts over (dcn-2611291045341738) and not its list. Nothing is destroyed: `abcd drain --full` and each issue's own record still hold the hand-backs. The start again was seen once here; the move to a new release was read in the code. No test ran. Related: iss-2612231314321826.

Added 24 December 2026, from a comparison of all the open records with each other: The checkout's `open/` folder is not enough once the list holds waiting pull requests (iss-2612231314321826): after one merges, the record stays in `open/` until the person pulls. Also drop an entry whose record origin's default branch, as last fetched, holds in `resolved/` or `wontfix/`. Test: merge an entry's pull request on the remote, fetch without pulling, start a drive; the entry is gone.
