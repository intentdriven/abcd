---
schema_version: 1
id: "iss-2612241233356840"
slug: "a-build-lane-s-brief-can-be-longer-than"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "second token audit, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/brief.go"
remedy: "Split the lane brief into the record with the lane's step, which every agent of the lane must read, and a conventions file beside it; have the brief open with its size and the files to read, and test that a long intent's brief says how many reads it takes."
---

A build lane's brief can be longer than one read returns: over 164 runs its median is 44 KB and the longest 335 KB, and of 33 whole-file reads 15 were paged and 2 were refused at the host's limit. An implementer that reads part of its brief can miss a constraint without knowing it.
