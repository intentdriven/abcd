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
remedy: "Separate the two sorts of cause at the open: a refused permission goes on being set aside, as TestUpdateSetsAsideAFileItCannotOpen requires, with a notice that the owner needs read access again; any other failure, endless replacement included, stops the write and leaves the named file in place, for a rerun to get past or, failing that, for the person to move."
resolution: "The write now stops, leaving each file untouched, when a transient cause hid a list file from its read: a failed open or read with permission not at fault, or a file swapped at every look. Its error gives the name and asks for a rerun and, if reruns go on failing, for the program writing the file to be ended or the file to be taken elsewhere. A refused permission is the lasting cause, and there the write proceeds and renames the file, byte for byte, so that it cannot block writes indefinitely. The notice carries the reader's reason with its remedy said of the file's new name: the list lacks any entry or newer state found only there, chmod u+r on that name opens it, and items shown as done or dropped should be compared with it. Every such remedy only adds the owner's read bit, so one a person acts on after the write, naming the old name where the folder now stands, leaves the folder as it was. abcd cannot make that comparison: the write saves what a read already gives from the remaining files, so their done and dropped marks stand, and a dropped branch whose tip is still the recorded commit is retired."
impact: fix
---

So long as one other list file is usable, a checklist write renames a list or copy even where all that went wrong is that opening or reading it failed, or that it was swapped at every look. Two sorts of cause lie behind that. A transient one, say another program that keeps putting a fresh file in its place, or a moment with no file handle to spare, may be over a second later. A lasting one, such as mode 000, holds until a person changes it. The write makes no difference between them. It gives the file, content untouched, a checklist.unreadable- name, reports that name, remembers it until told, and does not read it again. A drop commit found nowhere else then stops counting: the branch shows as owed, never as finished, because only a recorded commit that is still the tip retires one. A newer state found nowhere else is lost to the list too, even if the file is readable by the time the write checks it again. An entry found nowhere else disappears if the file still cannot be read at that check, whereas a file that reads by then gets the write refused. So a list that was ahead of the others falls back to theirs: an open entry can vanish, and one that had been reopened shows as dropped once more, retiring its branch while the recorded commit remains the tip. Having a drop tips file prevents none of it. Session start moves no such file, and no write overwrites a drop tips file that it cannot read.
