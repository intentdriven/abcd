---
schema_version: 1
id: "iss-2612241043292445"
slug: "a-guard-refusal-of-a-write-through-a"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, tenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/facilitatorstore.go"
remedy: "When the rule refuses because it could not tell where a variable points, say so in the refusal and say to spell the path out. Test, failing first: the refusal of such a line names the variable."
---

A guard refusal of a write through a variable does not name the variable. On 24 December 2026 a write to an agent's own folder, given through a variable, was refused under `facilitator-store-write` as a write to the person's settings file, and the message did not say that the variable was the cause (seen once by a reviewer; not reproduced). Any project under the shell guard can meet the same.
