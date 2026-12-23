---
schema_version: 1
id: "iss-2612231303092999"
slug: "a-checklist-that-a-build-of-current-main"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "checklist set --state dropped in a shared main checkout, 23 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/checklist.go"
remedy: "The checklist reader passes over an optional field it does not know, still scanning it for secrets, rather than refusing the whole file; and until a release reads dropped_heads, set warns, or leaves the field out, when the installed release would refuse the file."
---

A checklist that a build of current main has written dropped_heads into is refused whole by the installed 0.19.0 release, so every session reading through it loses the list. In a main checkout shared by sessions on two abcd versions, checklist set <id> --state dropped, run from a current-main build on an item that names a branch, records dropped_heads on that item (RecordDroppedHeads, added after v0.19.1 for iss-2612162309243963, so no release reads it yet) while the file keeps its v1 schema label. The 0.19.0 reader decodes strictly (decode calls jsonstrict.Decode; load in store.go turns any unknown key into a refusal), and the checked write put the same bytes in checklist.last-good.json, so the fallback fails too: 0.19.0, which the hooks run, says there is no checklist to show and counts 0 open items. A peer session reported it on 23 Dec at about 12:48Z; setting the item back to its earlier state, which clears the field, made both versions read the list again, and none of its 32 items had changed. The strict decode is deliberate at this boundary, since a key can carry a token as well as a value can, so a reader that passes over an unknown field must still scan it for secrets.
