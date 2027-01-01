---
schema_version: 1
id: "iss-2701011408083254"
slug: "newer-abcd-line-is-cut-off"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_screen.go"
remedy: "Fold the line at word breaks in sayGrey, as printLongLocked does; test first that at 80 columns the printed rows hold the whole restart command."
---

On the board of abcd drain --drive, the grey line about a newer abcd is cut at the width of the window, and the command that starts the drive again stands at its end. sayGrey adds the whole line as one row (internal/surface/cli/drain_drive_screen.go:466-479), which the live region fits with an ellipsis (internal/surface/cli/drivescreen/live.go, fit). The person has to open the log to read the command whole.
