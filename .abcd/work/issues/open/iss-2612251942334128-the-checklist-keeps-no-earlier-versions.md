---
schema_version: 1
id: "iss-2612251942334128"
slug: "the-checklist-keeps-no-earlier-versions"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "building the first part of the fix for iss-2612241040232726"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/store.go"
remedy: "On each write, keep the version it replaces outside the checkout (the latest twenty, plus one per day for a week), and add a checklist sub-command that lists those versions and restores a chosen one. A test writes a much shorter list over a long one and restores the long one with that command."
---

The checklist is held as one list and one copy of it, with no earlier versions, so there is nothing to go back to and no command that would. The change for iss-2612241040232726 moved the list to a new name and left keeping and restoring versions for later.
