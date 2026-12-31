---
schema_version: 1
id: "iss-2612310251016906"
slug: "a-step-that-found-a-request-past-its"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/connected_review.go"
remedy: "look for a kept answer again under the run's lock at the write, and take it up in place of retiring the request"
resolution: "a retiring write is not made where an answer to its request is kept, for the connected model and Codex, and that step files it"
impact: internal
---

A step that found a request past its time with no kept answer retired it even where the answer was kept before the step wrote: the key still matched, so the connected model's place was held, or a Codex place given to the host, and the answer already received was never filed. It needs a request past its longest call, as after a computer has slept. Found during a read-only review of the release's new code.
