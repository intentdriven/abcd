---
schema_version: 1
id: "iss-2612231415433560"
slug: "when-a-landing-s-preflight-stops-at"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/record-lint/main.go"
remedy: "In `cmd/record-lint/main.go`, print in two passes: every finding that is not a blocker first, then the blockers. The lines stay the same, one finding each, and so does the exit code. Nothing changes in the loop. Printing counts in place of warnings is a separate decision. Test: a tree with one blocker under an early path and more than 256 KiB of warnings; the last 256 KiB of the output must name the blocker. See it fail before the change."
---

When a landing's preflight stops at record-lint, the part of the log kept for the agent that repairs it can hold no blocking finding at all. record-lint prints about 1,600 warnings, and after a blocker that sorts early come more of them than the log keeps. `cmd/record-lint/main.go` prints every finding in path order, warnings and blockers mixed, and exits without repeating or counting the blockers. The drive keeps the output from the end, 256 KiB (`MaxPreflightLog`, `preflightfix.go`), and tells the agent to fix what it names; the step run by the host keeps the same tail. Measured in one log: 1,596 warnings, about 385 KB. Of 14 stored logs with a blocker, the last 256 KiB of 3 held none of their blockers, and of a fourth lacked one of four. No drive's landing was seen to be misled: this comes from the code and the stored logs. The log still ends by naming record-lint, so running it again shows the cause. Related: iss-46, iss-2611251828586044.
