---
schema_version: 1
id: "iss-2612241233381858"
slug: "a-plan-review-spends-many-of-its-calls"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "second token audit, 24 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/autoplan.go"
remedy: "Measure one auto-plan run first; then have the loop put a table into the review's brief with each cited id, its path, folder and title as cleaned one-line text, and each id that does not resolve, read at the tree the reviewer reads; the brief says the table gives the place only and that every record relied on is opened."
---

A plan review spends many of its calls looking up what the binary already knows: where a cited record is, its status folder and its title. The auditor counted 28 of about 49 tool calls in the record review and 17 in the design review.
