---
schema_version: 1
id: "iss-2612310242046658"
slug: "the-record-of-a-codex-profile-s-one-slot"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/codex_review.go"
remedy: "give codex only what is left of the stated deadline, with no load-gate credit, and start nothing once it has passed"
resolution: "codex is given what is left of the slot's deadline, with no load-gate credit, and is not started once it has passed"
impact: internal
---

The record of a Codex profile's one slot states a deadline, the start plus the role's timeout, that the launch did not keep to: codex was started on a fresh timeout after the checks had spent part of it, and a wait at the load gate stretched it further, so the profile could stay held past the time a refused second launch was told. Found during a read-only review of the release's new code.
