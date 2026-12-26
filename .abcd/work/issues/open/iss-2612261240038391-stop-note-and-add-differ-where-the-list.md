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

Where the folder at the old checklist name stands and the list and its copy are gone, the stop check tells the session to write nothing to the list until it is mended, while add starts a new list there and says so, so the two give a session opposite directions
