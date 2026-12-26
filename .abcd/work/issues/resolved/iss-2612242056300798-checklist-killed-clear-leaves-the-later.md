---
schema_version: 1
id: "iss-2612242056300798"
slug: "checklist-killed-clear-leaves-the-later"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of lane checklisttips-1224"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/heads.go"
remedy: "Before a write that removes a file entry for a name the list on disk still holds a tip for, land the list without that field while the file keeps its entry, then apply the change; test a writer killed at each step"
resolution: "no write takes an entry out of the tips file, so none can be lost before the list it belongs to is saved; this does without the two-step write the remedy describes. Wherever a writer dies, the result is the real drop's tip or an owed branch, and a newer tip in the list never takes over; where a drop uses a new spelling, the entry is replaced at once, and an interrupted write of that kind leaves the branch owed"
impact: fix
---

Take a dropped item's branch for which checklist.dropped-heads.json has one commit and the list a newer one that v0.19.2 added. If `set --clear-owner-refs` dies after saving the tips file and before saving the list, the entry is gone while the item is still dropped and still has the newer tip. The branch then counts as retired at that newer commit, and whatever was committed between the two drops out of the owed work
