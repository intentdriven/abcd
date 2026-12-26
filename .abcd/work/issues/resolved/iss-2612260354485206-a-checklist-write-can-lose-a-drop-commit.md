---
schema_version: 1
id: "iss-2612260354485206"
slug: "a-checklist-write-can-lose-a-drop-commit"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "joining the checklist move with the drop tips file"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/store.go"
remedy: "Let the first read of a change decide: when it went without the drop tips file, refuse before anything is saved."
resolution: "abcd now goes by what the first read of a change found. If that read had to do without the drop tips file, the change stops there: nothing is saved, and the refusal gives the cause. Running the command once more starts from a new read."
impact: fix
---

Recording a change could silently lose the commit noted for a dropped branch. abcd begins a change by reading the checklist. If checklist.dropped-heads.json could not be read or secret-checked at that moment, the items came back bare. When the same file then checked out fine later in the change, abcd saved the list and the tips file from those bare items, and a commit noted nowhere but inside the list was gone from both. The branch was reported as owed work once more.
