---
schema_version: 1
id: "iss-2701011408065887"
slug: "running-build-named-from-the-started"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_newer.go"
remedy: "Read the claimed release from the running copy and take only the commit of a dogfood build from the started path; test first with a started file that claims a release and a copy that claims none."
---

A drive whose build claims no release names the version it runs from the file it was started from, not from the private copy it runs. newDriveNewer hands the started path to driveBuildName (internal/surface/cli/drain_drive_newer.go:55-58), which reads whatever stands there by then. Where that file was replaced before the drive took its look, the grey line names the replacement as the running version.
