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
remedy: "Name in the refusal the file the guard judged the write to reach and why, and name facilitator.mode only where the write reaches the person's own settings file."
---

The shell guard's refusal of a write to a project's committed settings file speaks of the person's own settings file and of facilitator.mode, although the write touched neither. The reader is told of a change nobody made and is not told what the guard saw. Seen once, on 23 December 2026, with a write that put .abcd/config.json back to what the default branch holds. That the write is refused at all is settled by dcn-2612231246173990 (iss-2612231150023992); only the text is open. Any project that abcd manages keeps its settings in that file.
