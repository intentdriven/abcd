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
remedy: "Released readers cannot be changed, so stop writing dropped_heads into checklist.json while its schema is v1: keep the dropped tips in an owner-only file of their own beside it, and move a dropped_heads found in the list there on the next write. From this release on, a reader that meets an unknown optional key in an otherwise valid list shows the list and names the key, and a write is refused rather than losing it. Tests, seen to fail first: a list with a dropped branch item, written by the new code, decodes under the v0.19.0 item shape kept as a fixture; a drop still holds only at its tip; an unknown optional key is read, and a write over it changes no file"
---

abcd v0.19.2 writes a field into checklist.json that v0.19.0 and v0.19.1 refuse, so one item set to dropped hides the whole list from every session still on an older release. The file keeps the schema name abcd/checklist/v1 while its shape has grown, and those releases refuse a key they do not know

## Evidence (2026-12-24)

- A session on current code set one of 270 items to dropped at 14:53Z. Until 15:41Z, when the item was set to waiting again and the field went with it, the hooks of sessions in the same working copy on an older release saw no checklist, as one of those sessions reported. No item was lost in that time.
- Reproduced on a copy of that list in an empty repository: v0.19.0 answers that checklist.json does not decode as one v1 checklist, and v0.19.2 reads it. v0.19.1 was not run; its source has no such field either.
- On the same copy, with no last-good file beside it, `abcd checklist add` of v0.19.0 started a new list over the 270 items and kept one. iss-2612210147010741 stops that overwrite from v0.19.2 on, and cannot stop it in a release already installed.
- The field came in with commit 703093b992, and v0.19.2 is the first release that carries it.
- The list as it stood just before it was put right is kept, on that computer only, in the main checkout at `.abcd/.work.local/scratch/itd-149-1224/checklist-before-fix.json`.
- Until this is fixed, setting no item to dropped avoids it.
