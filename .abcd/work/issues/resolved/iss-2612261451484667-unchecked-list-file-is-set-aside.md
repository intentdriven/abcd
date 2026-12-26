---
schema_version: 1
id: "iss-2612261451484667"
slug: "unchecked-list-file-is-set-aside"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "joining the checklist move with the drop tips file"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/moved.go"
remedy: "Refuse a write whose read could not check a list file for secrets, before anything is kept or changed, and name the file."
resolution: "A write is now refused where the read it was built on could not check a list file for secrets, whether or not there is a drop tips file and whether or not the write moves the list. Nothing is set aside, written over or put on record. Where a list still reads, the refusal names the drop tips file if the same fault left that out, and otherwise the file that was not checked. Running the command again clears a fault that passes; one that stays is cleared by repairing what abcd lint names, or by a person moving the named file out of the way. A file checked and found bad, or one this account may not read, is set aside; a write over a file the read itself got nothing from, for a cause that may pass, is refused as well (iss-2612261503101696). A session start already moved nothing over a file it could not check."
impact: fix
---

A checklist write gives a list file that its read could not check for secrets the same treatment as one that was checked and found bad. Where the scanner errors on one file, the write sets that file aside, or writes over it, and a commit recorded only inside it is no longer in force. A drop tips file makes such a write refuse; a working copy with none, a list not yet moved among them, has nothing that does.
