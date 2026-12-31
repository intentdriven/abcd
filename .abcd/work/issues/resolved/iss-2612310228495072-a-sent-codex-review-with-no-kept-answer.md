---
schema_version: 1
id: "iss-2612310228495072"
slug: "a-sent-codex-review-with-no-kept-answer"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/codex_place.go"
remedy: "store the bound with the sent mark and use it in recovery, status and drain; count a place with none on the settings as before"
resolution: "a sent codex place keeps stale_at, set from the time limit its launch was started with, and recovery, status and drain read it"
impact: internal
---

A sent Codex review with no kept answer was retired on a bound computed from the settings as they stood at the step reading it, not from the time limit its launch was started with. A role's timeout shortened during a launch gave the review to the host while the launch could still answer, and the answer then had no place; a timeout lengthened after a step stopped put off the recovery by as much as a day. Found during a read-only review of the release's new code.
