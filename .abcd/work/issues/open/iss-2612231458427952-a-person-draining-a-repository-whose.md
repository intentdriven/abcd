---
schema_version: 1
id: "iss-2612231458427952"
slug: "a-person-draining-a-repository-whose"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "In `checkStageFiles`, delete the one row for the stage home's `.gitconfig`. Keep the rows for the shell file and the driver's git file, which are written only at the start, and add no comparison after the reset. Correct \"the files a stage's shell reads\" in the brief's `04-surfaces/35-drain.md`. The planned fence (spc-2610161751056096) denies a stage that write, so there such a test fails inside its stage; note that in the spec. Test, seen failing first: turn the home's case in `TestTheCheckComparesWhatALaunchReads` round, so that a changed `.gitconfig` passes the check and `ResetStageHome` puts abcd's bytes back."
---

A person draining a repository whose tests or scripts set a global git option loses the rest of an unattended `abcd drain --drive`: it ends, exit 2, saying the stage's git configuration differs from what abcd wrote. The message names no file, cause or remedy. `checkStageFiles` compares the stage home's `.gitconfig` byte for byte before each step, although `ResetStageHome` writes it afresh before every launch and preflight. The stage's shell and the drive's own preflight both use that home, so the drive can also end after a preflight that passed, before the push. The lane's work is kept, and a new drive ends the same way after the next stage or preflight that runs those tests. It needs such a repository; abcd's own is not expected to be one, and no case was seen. Read in the code; no test was run. The person's own git settings are not touched.
