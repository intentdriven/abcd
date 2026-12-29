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
remedy: "When the id is not found and the list went unread, have the refusal carry what the reader said"
resolution: "For an unfound id, show and set now quote the reader if it could not get at the list, and tell the caller about any file the reading skipped. This branch got the fix together with its change of file name; the reader's unread field is now filled in on all readings that return no list"
impact: fix
resolved_by:
  commit: "d5fb9b99b9"
---

With a checklist that the reader gets nothing from, abcd checklist show reports an unknown id. Whoever asked cannot then tell whether the item is absent or the list was never looked into, though abcd checklist alone does make that difference visible
