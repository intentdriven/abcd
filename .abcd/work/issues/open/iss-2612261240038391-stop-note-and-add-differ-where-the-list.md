---
schema_version: 1
id: "iss-2612261240038391"
slug: "stop-note-and-add-differ-where-the-list"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "settling what the reviews of the drop tips change left"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/checklist_behind.go"
remedy: "Decide whether a session may start a new list there, and word the stop note for that case to match"
---

A checkout can hold the checklist.json/ folder with neither checklist.live.json nor checklist.last-good.json next to it. In that state the stop note asks the session for no writes until the list has been mended, yet add goes ahead, creates a fresh list and reports having done so. The session is left holding two instructions that pull against each other
