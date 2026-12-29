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
resolution: "A change whose first read passed checklist.dropped-heads.json over is refused with that read's reason, and nothing is saved, whatever a later look at the file finds; running the command again reads afresh. The commit this protects is one recorded only inside a list file that the same read could not use either, such as the last good copy: a write would set that file aside without taking the commit from it. A commit in a list file the read did use is carried over without the refusal, since a write takes those from disk. This particular refusal needs a drop tips file. A transient cause that hides a list file is refused separately, with or without one: iss-2612261451484667 covers the secret check and iss-2612261503101696 the read. A list file judged bad, or kept from this account by a lasting cause, still goes aside under a name the write reports, and no commit is carried over from it."
impact: fix
---

A checklist write built on a read that did without checklist.dropped-heads.json could take the commit noted for a dropped branch out of force. That needs a commit which one list file records inside an item, while neither another list file nor the tips file holds it, and a read that can use neither that list file nor the tips file. One failed secret scan of the last good copy does both, because one scanner serves the whole read and vouches for nothing after a failure. The write holds the copy to what the read found, sets it aside and takes no commit from it. The set-aside file still holds the commit, but no read takes it from there, so the branch counts as owed work.
