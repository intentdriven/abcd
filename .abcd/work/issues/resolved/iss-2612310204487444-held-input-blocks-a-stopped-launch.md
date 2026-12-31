---
schema_version: 1
id: "iss-2612310204487444"
slug: "held-input-blocks-a-stopped-launch"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "read-only review of the release's new code"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/proc.go"
remedy: "write the input through a pipe abcd owns and close it after the same grace the output gets"
resolution: "the input is written through the launch's own pipe, closed after the grace, and the run says a process may still be running"
impact: internal
---

A launch given input on stdin waited for that input to be written for as long as any process held the other end, so a process that had left the launch's group and never read it kept a stopped or finished launch, and the profile it holds, from returning.
