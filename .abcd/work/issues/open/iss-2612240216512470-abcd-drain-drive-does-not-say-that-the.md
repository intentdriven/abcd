---
schema_version: 1
id: "iss-2612240216512470"
slug: "abcd-drain-drive-does-not-say-that-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Before the drive's question, and with `--yes`, print the warning the bare verb prints. Add a row to the full plan, which every log starts with, naming the rule's record and each loosened floor. Say it again when a later move's list differs from the one last said. Print nothing when no floor is loosened. Correct the brief's section on loosened floors to name the drive. Correct it, too, where it calls the rule committed history: the rule is read from the checkout's files. Tests: a record that takes severity major shows the line in the start, the plan and the log; the strict baseline shows none. Build this before or with iss-2610161655393137, which loosens this repository's own rule."
---

`abcd drain --drive` does not say that the repository's own rule loosens abcd's floors. A repository's decision record may let a drain take issues of severity major or critical, or security issues, which abcd otherwise leaves to a person. abcd promises to name each such floor. The dry run and every move of the bare `abcd drain` do so (`warnLoosened` in `internal/surface/cli/drain.go`). `abcd drain --drive` makes its moves through the same function, which returns the list (`DrainResult.Loosened`), but it prints the list nowhere: not in the short start, the full plan, the log, the board or the last lines. A person who starts a drive without a dry run is not told that the count of eligible issues may include serious ones. Which issues a drive takes, and every check on a lane, stay as they should be; only the line is missing. This has been so since the first release with the drive, v0.16.2. Found by reading the code; no drive was run.
