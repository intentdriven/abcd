---
schema_version: 1
id: "iss-2612111459402750"
slug: "when-the-drive-s-settings-check-fails"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Report a settings-check failure after a passing preflight as its own event, saying the preflight passed and naming the check that stopped the lane"
resolution: "A settings or pinned-binary check that stops a lane after its preflight passed is now its own event: the drive says the preflight passed and names the check that stopped the lane, and the lane's refusal no longer reads as a failed preflight"
impact: fix
---

When the drive's settings check fails after a lane's landing preflight has passed, the drive logs that the lane's preflight failed. The preflight minted its push receipt; only the settings check failed, so the log blames the wrong step.
