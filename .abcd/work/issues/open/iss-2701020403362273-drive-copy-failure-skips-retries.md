---
schema_version: 1
id: "iss-2701020403362273"
slug: "drive-copy-failure-skips-retries"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "On a resuming start count a failed copy as a failed start: make the copy inside the attempt that is tried again, so the further tries and the return to the old version apply."
---

A drive that has just taken a release gets no further try and no way back when it cannot make its private copy of the new binary. The drive swaps the release in and starts itself again; the new process copies itself first, and the copy fails because the disk is full or the lock of the copy folder is not had in time. runDrive (internal/surface/cli/drain_drive.go) returns at once, before the further tries and before the return to the old version. The drive ends on a fault that may pass by itself, and the refusal names neither the kept copy nor the command that goes on. The state of the drain is kept and a new start takes it up. Read in the code, not run.
