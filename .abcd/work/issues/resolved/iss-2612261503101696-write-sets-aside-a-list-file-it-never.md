---
schema_version: 1
id: "iss-2612261503101696"
slug: "write-sets-aside-a-list-file-it-never"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "joining the checklist move with the drop tips file"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/store.go"
remedy: "Tell the causes apart where the file is opened: keep setting aside a file refused for permission, as TestUpdateSetsAsideAFileItCannotOpen requires, and say in the notice that the kept file needs its owner's read permission back; for every other failure, a file replaced at each look among them, refuse the write, name the file and leave it, so that running the command again clears a passing one, and say that moving the file aside clears one that stays."
resolution: "A write is now refused, with every file where it was, where its read got nothing from a list file for a cause that may pass: an open or a read that failed for a reason other than permission, or a file replaced at each look. The refusal names the file, says to run the command again, and, where that keeps failing, to stop what writes the file or move it aside. A file this account may not read is still set aside unchanged, so writes are not blocked. The reason the reader gives, which the write's notice repeats, now says to chmod 600 it, that an entry or a later state only it holds is then not in the list, and to check what shows as done or dropped against it. That check is the person's: the list such a write builds is the one a read already answers from the other files, so what they mark done or dropped counts so, and a dropped branch still at its recorded commit is retired."
impact: fix
---

Where another list file reads, a checklist write sets aside a list file or copy whose content the read never saw, when the reason is that the file could not be read or was replaced each time it was read. Some causes pass by themselves: a program that keeps renaming a new file over it, and an open or a read that fails for a reason of the moment, such as no file handle being free. A permission the owner lacks, as at mode 000, does not pass: the person has to put it right. The write treats these alike. The file is kept unchanged under a checklist.unreadable- name, which the notice gives and which stays on record until told, and nothing is read from it again. A drop commit only it held stops counting, which leaves the branch owed and not finished, since a branch is retired only by a recorded commit that is still its tip. A later state only it held stops counting too, even where the file reads again when the write looks a second time. An entry only it held is no longer listed where the file is still unread then; where it reads by then, the write is refused instead. So where that file was newer than the others, the list goes back to what they say: an open entry can drop out of view, and an entry reopened there reads as dropped again, which retires its branch while the recorded commit is still the tip. A drop tips file does not stop this. A session start moves nothing over such a file, and a write never replaces a drop tips file it cannot read.
