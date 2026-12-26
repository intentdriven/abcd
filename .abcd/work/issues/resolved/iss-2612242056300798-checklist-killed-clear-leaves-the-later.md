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
resolution: "no write removes an entry from the tips file, which does away with the removal the remedy put in order and with its two-step write. A drop cut short between the two files leaves the commit it read in the file: where the saved list has the item dropped under that spelling, that commit counts, and where the saved list still has an old spelling the branch is owed. A newer tip inside the list does not take over from a commit the file holds"
impact: fix
---

Take a dropped item's branch for which checklist.dropped-heads.json has one commit and the list a newer one that v0.19.2 added. If `set --clear-owner-refs` dies after saving the tips file and before saving the list, the entry is gone while the item is still dropped and still has the newer tip. The branch then counts as retired at that newer commit, and whatever was committed between the two drops out of the owed work
