---
schema_version: 1
id: "iss-2612311753312002"
slug: "staging-a-transcript-reads-every-other"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "release review against v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/staging.go"
remedy: "Filter the directory names by the writer's key before reading any sidecar, keeping the check of both ids on what matches; a test stages one new key among 100 others and sees no unrelated sidecar opened."
---

Staging one transcript reads and validates the metadata file of every transcript already staged. stageLocked (internal/core/history/staging.go:502) calls listStaged (:631), which reads every sidecar, to find at most one earlier copy of one session. history.PlacePending stages in a loop (internal/core/history/pending.go:336), so 200 waiting sessions cost 19,900 sidecar reads. Read from the code, not run.
