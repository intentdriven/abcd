---
schema_version: 1
id: "iss-2612231417031348"
slug: "the-shell-guard-s-refusal-of-a-write-to"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "review of the provider review change, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/facilitatorstore.go"
remedy: "Have the rule for the person's own settings file answer only where the write reaches that file, and name in each refusal the file the guard judged the write to reach and why."
---

The shell guard's refusal of a write to a project's committed settings file speaks of the person's own settings file and of facilitator.mode, although the write touched neither. The reader is told of a change nobody made and is not told what the guard saw. Seen once, on 23 December 2026, with a write that put .abcd/config.json back to what the default branch holds. The refusal itself is not settled either: the rule for the person's own settings file answered a write to another file (iss-2612231150023992). Any project that abcd manages keeps its settings in that file.
