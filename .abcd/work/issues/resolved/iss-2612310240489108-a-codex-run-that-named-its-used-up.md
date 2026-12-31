---
schema_version: 1
id: "iss-2612310240489108"
slug: "a-codex-run-that-named-its-used-up"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/codex_review.go"
remedy: "read the reset time from the same message the classification uses"
resolution: "one message, the failed turn's else the last error event's, is read for both the cause and the reset time"
impact: internal
---

A Codex run that named its used-up allowance and the time it ends only in an error event, with no failed turn, was classed as a used-up allowance but its reset time was not read, so a build asked again every fifteen minutes until the time passed, each try a launch bound to fail. Found during a read-only review of the release's new code.
