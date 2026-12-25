---
schema_version: 1
id: "iss-2611241230014263"
slug: "over-long-scratch-tree-defeats-cleanup"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules/defaults/rules.json"
remedy: "Add a SCRATCH rule: a session or test that builds a tree past PATH_MAX or with hostile names removes it before it ends, targeting only the absolute path it created inside its own scratchpad, checked non-empty and not a symlink by lstat first, with a descriptor-relative delete (Go os.RemoveAll, which uses unlinkat; t.TempDir in tests), and proves it gone by lstat, never by rm -rf's exit status"
---

A session that built a directory tree deeper than macOS's 1,024-byte PATH_MAX in its scratchpad (a lifeboat-worktree session in another local account, 250 or more levels of 60-character names under scratchpad/deep/src, beside hostile1) left it behind. Nothing removed it by the usual route: rm -rf, run as root on macOS, printed nothing, exited 0 and left the tree in place, while the same command without -f printed "rm: fts_read: File name too long"; find stops the same way; the boot-time dirs_cleaner moved the old /private/tmp into /private/var/dirs_cleaner and could not delete it either. Time Machine then reported it as 'could not be backed up' on every backup to one destination, the warning outlived excluding the parent until that destination backed up again, and the person lost a morning to it. Deleting it took a descriptor-relative delete (Python shutil.rmtree under raised open-file, recursion and stack limits). abcd's SCRATCH domain says where working files go, but not that a pathological tree (over-long path, hostile names) is torn down before the session ends, nor that a plain rm -rf can report success on a tree it did not remove.

## Note, 24 December 2026, fourteenth round

Seen again on 24 December on a Mac. A trial left a chain of 60 folders with names of 200 letters, and Time Machine, meeting paths longer than it can copy, stopped with an error and had to start again: two backups of the whole computer failed, about two hours of copying each, and some 138 GB of disk space was kept from coming back. It was found only by reading the backup's log. Asked for as well: where abcd gives an agent a folder for a trial, it looks at the longest path when the trial ends, and `abcd sweep` names each path over the system's limit, with a way to shorten it that deletes nothing. Test, failing first: sweep names the one path over the limit in a trial's folder, and names none where every path is under it.
