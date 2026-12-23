---
schema_version: 1
id: "iss-2612231433185998"
slug: "checklist-add-writes-a-new-list-over-two"
severity: "major"
category: "bug"
source: "review-followup"
found_during: "review of the records-1223f branch, 23 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/store.go"
remedy: "When a checklist file exists and neither copy decodes, add, like any write through checklist.Update, refuses, exiting non-zero as the store's other refusals do, names checklist.json and checklist.last-good.json, and leaves both untouched; it never starts a new list over them, and commands/checklist.md changes with it. Test: an undecodable list plus checklist add leaves both files byte-identical and exits non-zero."
related_issues: [iss-2612231303092999]
---

When neither checklist copy decodes, abcd checklist add writes a new list over both files, and every item they held is lost. checklistWrite (internal/surface/cli/checklist.go) runs inside checklist.Update (internal/core/checklist/store.go), which refuses a change only when checklist.json fails its mode or owner check (fileGate, ErrNotKept) and otherwise hands the change what Read returns. When checklist.json and checklist.last-good.json both fail to decode, Read answers FromNothing, checklistWrite replaces the list with an empty one, add appends its item, and write puts that one-item list in both files; the notice says only that the write starts a new list, and commands/checklist.md describes that as the behaviour. set is spared, because an id on an empty list is refused before anything is written. v0.19.0, v0.19.1 and current main share the path. Two copies that both fail to decode is the state iss-2612231303092999 describes, where a field a released reader refuses lands in both files from the same bytes: a session on that release is told there is no checklist, and its next add destroys the list. The store already refuses the mode and owner case because a new list written over a refused one would hide what it held; a file that does not decode has the same ground and no refusal. Found by reading the code; not run.
