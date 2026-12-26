---
schema_version: 1
id: "iss-2612261150102413"
slug: "checklist-show-calls-an-unread-list-a"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "settling what the reviews of the drop tips change left"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/checklist.go"
remedy: "Refuse a missed look-up with the reader's reason where the list was not read"
resolution: "show and set refuse a missed look-up with the reader's reason where the list was not read, and say that a file was passed over where one was. The repair came onto this branch with the move off the old name; every answer without a list now also carries the reader's unread mark"
impact: fix
resolved_by:
  commit: "d5fb9b99b9"
---

abcd checklist show answers that no item has the id when the checklist could not be read at all, so an unread list looks like a missing item; the bare verb tells the two apart
