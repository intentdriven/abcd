---
schema_version: 1
id: "iss-2612241552008275"
slug: "checklist-field-hides-list-from-older"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "autonomous run of 24 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/checklist.go"
remedy: "As dcn-2612241604318788 rules, amending one clause of dcn-2612162357258032: keep the tips in a file of their own beside the list, held to the same checks as the list (tracked, mode, owner, link, secret scan, the guard refusing the file tools), and write no dropped_heads into a v1 list; the reader stays as strict as it is (invariant 24, adr-2610222026265719). The cost that decision accepts: v0.19.2 finds no tip, counts those branches as owed again, and can write the field back. So a field found in the list moves to the new file on the next write, and a tip already there is never replaced by one from the list. An older release moves an item without touching the new file, so a tip there counts only while its item is dropped: any other entry is ignored, never a refusal of the list, and is removed on the next write. A change to the references of a dropped item keeps its tip; only setting the state to dropped reads it again. The lane changes 40-checklist.md, commands/checklist.md, the command help and its generated reference with it. Tests, seen to fail first: a list with a dropped branch item decodes under the v0.19.0 item shape kept as a fixture; a drop holds only at its tip; a list that already holds the field is moved; the two tips disagree; an item moved out of dropped by a write that leaves the new file alone retires nothing, and the list still reads; a dropped item's references change after its branch moved, and the tip stays; a writer is killed between the two files"
resolution: "the tips a drop records are kept in checklist.dropped-heads.json beside the list, under the list checks and the guard refusal; no write puts dropped_heads into the list, so v0.19.0 and v0.19.1 read it; a list that holds the field moves it on the next write, or when a session start moves the list off its old name, never over a tip the file holds; an entry is honoured only for an item in state dropped that still refers to the branch, and, unlike the remedy, which had such an entry cleared by the following write, writes keep an entry that has stopped applying: a write has no means of knowing whether an entry is spent or belongs to a list that could yet be restored, and a kept entry has no retiring effect for as long as its branch goes unnamed by every dropped item with that id (a write does remove an entry in two other cases: one respelt, and one under an id that a join of list files has given to other work); a tip is read only at a drop or for a newly named branch; a name that respells a recorded one still on the item gets no tip, nor do two such names with none recorded, and a tip read under a new spelling takes the old entry's place; a tips file that fails the checks retires nothing, including a tip still sitting in the list, is said at the terminal and at a session start where there is a list, and refuses a write. v0.19.2 never opens the file, so a branch dropped here is owed work to it, which dcn-2612241604318788 accepts"
impact: fix
resolved_by:
  commit: "4b911203c6"
---

abcd v0.19.2 writes a field into checklist.json that v0.19.0 and v0.19.1 refuse, so one dropped item that names a branch the checkout holds hides the whole list from every session still on an older release. The file keeps the schema name abcd/checklist/v1 while its shape has grown, and those releases refuse a key they do not know

## Evidence (2026-12-24)

- A session on current code set one of 270 items to dropped at 14:53Z. Until 15:41Z, when the item was set to waiting again and the field went with it, the hooks of sessions in the same working copy on an older release saw no checklist, as one of those sessions reported. No item was lost in that time.
- Reproduced on a copy of that list in an empty repository: v0.19.0 answers that checklist.json does not decode as one v1 checklist, and v0.19.2 reads it. v0.19.1 was not run; its source has no such field either.
- On the same copy, `abcd checklist add` of v0.19.0 replaced the 270 items with a new list that held only the added one. The copy had no last-good file beside it; one would not have helped, since every write saves one text to both files, and that release then replaces the two. iss-2612210147010741 stops that overwrite from v0.19.2 on, and cannot stop it in a release already installed.
- The field came in with commit 703093b992, and v0.19.2 is the first release that carries it.
- The list as it stood just before it was put right is kept, on that computer only, in the main checkout at `.abcd/.work.local/scratch/itd-149-1224/checklist-before-fix.json`.
- Until this is fixed, two things avoid it: set no item to dropped, and change nothing on an item already dropped, since v0.19.2 adds the field on a `set` that leaves the item dropped while it names a branch the checkout holds and has no tip yet. Moving such an item to another state is safe.

## Grounds

- pursued: the v0.19.0 item type can decode any list written here, and a drop still covers its branch at the noted commit; an older release refusing a list this one wrote, or a commit after a drop not counted as owed, would show it wrong
