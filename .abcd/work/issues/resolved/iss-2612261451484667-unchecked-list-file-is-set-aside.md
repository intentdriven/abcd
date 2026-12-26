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
resolution: "A checklist write now stops at once: if the read behind it failed to run the secret check on any list file, it changes and records nothing, and a move or a drop tips file makes no difference. While a list reads, the error names the drop tips file where the fault cost the read that one too, and the unchecked file where it did not. A rerun gets past a transient fault that has ended. One that goes on ends when somebody fixes what abcd lint reports, or when a person takes the named file elsewhere. Files judged bad, and files under a lasting cause, are still renamed. The other transient causes of a read are refused as well (iss-2612261503101696). Session start needed no change, since it left an unchecked file alone already."
impact: fix
---

A checklist write gives a list file that its read could not check for secrets the same treatment as one that was checked and found bad. Where the scanner errors on one file, the write sets that file aside, or writes over it, and a commit recorded only inside it is no longer in force. A drop tips file makes such a write refuse; a working copy with none, a list not yet moved among them, has nothing that does.
