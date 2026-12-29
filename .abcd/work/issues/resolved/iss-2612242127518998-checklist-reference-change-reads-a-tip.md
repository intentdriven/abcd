---
schema_version: 1
id: "iss-2612242127518998"
slug: "checklist-reference-change-reads-a-tip"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of lane checklisttips-1224"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/checklist.go"
remedy: "Look a tip up when the item is dropped, or when a change gives it a branch it lacked; otherwise leave a missing tip missing, which keeps the branch owed up to the item's next drop"
resolution: "git is now asked for a tip in two cases only, a drop and a branch new to the item; other changes fill in nothing, and a branch lacking a tip stays on the owed list until it is read in one of those two ways"
impact: fix
---

Where a dropped checklist item has a branch with no tip on record, any later change to its references records wherever the branch points by then. Work committed after the drop is then retired although nobody dropped the item again. The cases are a drop of two capitalisations of one name, a drop tips file that was moved aside, and a drop made by v0.19.0; v0.19.2 behaves the same way
