---
schema_version: 1
id: "iss-2612231240380174"
slug: "a-drive-opens-the-next-lane-after-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "fixing iss-2612231233281485"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal.go"
remedy: "End the drive, not only the lane, when the first preflight of a drive ends on the missing-target line of make or passes and leaves no receipt, naming what the target must do; count it once a drive, so a lane-specific fault still ends the lane alone. Have drain --dry-run and abcd build say that the target is missing, as a warning. Test first, in the loop package: a drive with two eligible issues whose preflight passes and leaves no receipt ends after the first, with the second neither reserved nor judged."
---

A drive opens the next lane after a preflight that can land nothing. When make reports no rule for the preflight target, or the preflight exits 0 and leaves no receipt for the head, abcd drain --drive hands back that one issue and opens the next, so agents build, review and lose one lane after another until the end time or the cap. No later lane can do better, because a lane may not change the make files or scripts/. The start now refuses a repository whose make file cannot hold the target (iss-2612231233281485); what is left is a target that comes through an include and is not there, and one that writes no receipt. The dry run and abcd build do not say either that the target is missing. Nor do the short lines of the start: where the target could not be checked, only the full plan and the log say so. Graded minor: the plan names the requirement before the yes, each handed-back lane names its cause, and the end time bounds it. Read in the code, not run.

Added 23 December 2026: the warning asked for here in `drain --dry-run` and `abcd build` is now part of iss-2612232218277597, which covers the build and the drain that an agent runs. What stays here is the drive that opens a next lane after a preflight that can land nothing.
