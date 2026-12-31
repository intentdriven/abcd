---
schema_version: 1
id: "iss-2612310058405888"
slug: "session-start-repeats-work-per-pending"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "read of the transcript store findings"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_session_end.go"
remedy: "Placement asks git for the root commit alone, keeping the absent-repository and failed-git answers apart, and the lane lookup filters names by the writer's key before reading any metadata"
---

A session start that finds many transcripts left pending does the same work again for each one. Filing a copy runs the whole setup survey of its working directory, ignore preview and its git calls included, to learn only the repository root and root commit; and each copy filed into a lane first lists the lane and reads the metadata of every entry already there, so the reads grow with the square of the backlog. The first prompt waits for all of it.
