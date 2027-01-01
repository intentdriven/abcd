---
schema_version: 1
id: "iss-2701011734396877"
slug: "guard-off-lessons-still-claim-a-guard"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "restoring changed acceptance criteria"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/defaults/guard.json"
remedy: "Give each lesson of a disabled registry wording that claims no running guard, and add a test over the rendered disabled lessons that fails on any such claim"
---

With the shell guard switched off, lessons in the bundled registry still word themselves as though a guard runs. itd-2611041636196213 accepted that no line claims a guard is running, and its criterion was later narrowed to exempt eleven registry entries that kept such wording. The product thinker has ruled that the promise is kept, so those texts are to be corrected; the set has since grown, and a search of the why and successor texts for the word guard finds 22 entries, among them the agent-launch, run-cancel, stash and allow entries
