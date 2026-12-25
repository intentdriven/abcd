---
schema_version: 1
id: "iss-2612232307406851"
slug: "a-plan-can-grow-so-near-the-size-cap-of"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fifth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/intent"
remedy: "Have `abcd intent ready` warn when the record, with the audit its criteria will need, comes near the cap, and say how near."
---

A plan can grow so near the size cap of a record that the audit its criteria need at the close no longer fits, and it is a review that says so. On 23 December 2026 one plan grew to near the 256 KB cap, so near that its own close audit would have passed the cap at land; that cost one review round and then a split into two intents. Any project with large intents has the same.
