---
schema_version: 1
id: "iss-2612132126158264"
slug: "a-drive-start-s-refusal-kept-over-a-stop"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Break the start's retry loop and skip driveGoBack on any refusal kept over a stop (driveKeptOverStop), whatever was heard, so a part-way checkout always waits for the person; a test kills the start's merge with no signal reaching the drive and finds no retry and no go-back, and another delays the heard record past the read and finds the same."
---

A drive start's refusal kept over a stop (a fast-forward of the checkout a stop cut short, or a held setting changed before the merge) can still be retried, and followed by the go-back to the kept copy, when the drive did not record the person's signal in time: the deferred read in runDriveLocked (internal/surface/cli/drain_drive.go) looks at the heard signal once with no wait, and a kept refusal skips the start's two-second stop wait, so on a loaded machine a Ctrl-C not yet recorded leaves the attempt unstopped; and a signal that kills the start's merge but never reaches the drive leaves a kept refusal with nothing heard, so the start is retried over the part-way checkout and, under --after-update, driveGoBack runs. commands/drain.md says such a refusal stays refused until the person settles it, which these two paths do not keep.

Since the drive-hook fix (iss-2612131638030281) merged, a retried start that passes over such a part-way checkout also re-records the held runs' fingerprints (rebaseHeld, after the start's fast-forward in internal/core/implement/loop/terminal.go), so their next step no longer stops at its configuration check, which was the last place the part-way state was named to the person. The bytes are still origin's proved tip's, so the proof holds and the stop is what is lost; the same remedy closes it.
