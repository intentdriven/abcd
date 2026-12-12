---
schema_version: 1
id: "iss-2612100358477490"
slug: "a-drive-s-live-output-does-not-say-when"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/terminal.go"
remedy: "When the terminal opens a lane (the opened-event path in terminal.go), emit each line of the start's review diagnostics as a note, with a test that a drive started after a class-map edit shows the line."
---

A drive's live output does not say when a run starts on a changed review set. Since dcn-2612100207502352 a run a drive starts on a class map, effort or review set other than the one the drive's question showed writes a line naming the change in its run record and in the start result's diagnostics (reviewDrift in reviewset.go), but the drive loop never prints a lane start's diagnostics, so the person watching the drive does not see it. The wiring waited because terminal.go was held by other reservations.
