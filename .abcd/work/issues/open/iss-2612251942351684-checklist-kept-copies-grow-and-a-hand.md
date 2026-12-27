---
schema_version: 1
id: "iss-2612251942351684"
slug: "checklist-kept-copies-grow-and-a-hand"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "building the first part of the fix for iss-2612241040232726"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/moved.go"
remedy: "Cap the kept copies at a fixed count, removing the oldest when a new one is made, and add a checklist sub-command that removes an entry from the list and its copy in one write, with the page saying that hand edits are read back from the copy."
---

Two matters of housekeeping follow from the checklist's new layout. Each time files that differ are merged, the losing one is copied to checklist.kept-<stamp>.json, and nothing ever trims those copies. And an entry that a person deletes from checklist.live.json by hand is still in checklist.last-good.json, so the next read, which takes every entry either file holds, shows it again. Follows from iss-2612241040232726.
