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
remedy: "Keep the strict reader (invariant 24, TestDecodeIsStrict) and keep dropped_heads out of checklist.json, so every released reader can still read the list: set --state dropped writes each branch's tip to a sidecar beside it in the local tier, such as checklist.dropped-heads.json, which no released reader opens, in the same locked Update, decoded strictly, validated and secret-scanned as checklist.json is; the owed reader counts a sidecar entry only while checklist.json holds that item in state dropped, so a released writer that changes the item leaves no stale exemption, and a sidecar that fails its checks exempts nothing; a write that cannot decode the sidecar refuses rather than replacing it, as iss-2612231433185998 asks of the list itself; and a write over a checklist.json that still carries dropped_heads moves them to the sidecar. Tests: after set --state dropped, checklist.json carries only keys v0.19.1's strict reader knows; the owed reading still leaves the dropped branch out; a sidecar entry for an item no longer dropped is ignored. Proposed over holding the field back, which would bring back iss-2612162309243963 until every session's release reads the field, and no record sets a supported-release floor that says when that is."
related_issues: [iss-2612231433185998]
---

A checklist that a build of current main has written dropped_heads into is refused whole by the installed 0.19.0 release, so every session reading through it loses the list. In a main checkout shared by sessions on two abcd versions, checklist set <id> --state dropped, run from a current-main build on an item that names a branch, records dropped_heads on that item (RecordDroppedHeads, added after v0.19.1 for iss-2612162309243963, so no release reads it yet) while the file keeps its v1 schema label. The 0.19.0 reader decodes strictly (decode calls jsonstrict.Decode; load in store.go turns any unknown key into a refusal), and the checked write put the same bytes in checklist.last-good.json, so the fallback fails too: 0.19.0, which the hooks run, says there is no checklist to show and counts 0 open items, and its next checklist add writes a new list over both files (iss-2612231433185998). Seen on 23 Dec at about 12:48Z: setting the item back to its earlier state, which clears the field, made both versions read the list again, and none of its 32 items had changed. The strict decode is deliberate at this boundary (invariant 24): a key can carry a token as well as a value can, so the reader stays strict and the fix is in what the newer writer puts in the file.
