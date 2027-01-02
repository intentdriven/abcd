---
schema_version: 1
id: "iss-2701020403387289"
slug: "drive-copy-may-be-another-build"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/selfcopy.go"
remedy: "Before copying, make sure the file has not been altered since this process began; if it has, stop and ask the person to run the start command again."
---

The private copy a drive makes of itself can hold another build than the one that started. RunFromCopy (internal/core/runner/selfcopy.go) reads the file at the path the process started from and does not check that it is still the file that is running. Where a drive is started through scripts/abcd.sh and another call relinks the shared build in the moment between, the stages and hooks of the run use another build than the drive itself. The window is very short and nothing is lost unless the two builds disagree. Read in the code, not run.
