---
schema_version: 1
id: "iss-2701011407395523"
slug: "no-test-of-the-drive-preflight-log"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Call drivePreflight with a log buffer and a failing program and expect the output of the program in the buffer; see it fail with the log left out of the writers."
---

No test would fail if the preflight that abcd drain --drive runs stopped writing its output to the log kept for a fix round. drivePreflight adds that writer only when it is given one (internal/surface/cli/drain_drive.go:2063-2066), and every test that calls it passes none. A failed preflight would then be noted with no output, the note would be refused and no fix round would open.
