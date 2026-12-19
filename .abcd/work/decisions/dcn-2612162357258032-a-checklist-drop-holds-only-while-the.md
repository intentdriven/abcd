---
id: dcn-2612162357258032
slug: a-checklist-drop-holds-only-while-the
date: 2026-12-16
on_auto: true
---
2026-12-16 — A checklist drop holds only while the branch tip is the one recorded at the drop (iss-2612162309243963). The checklist item had no sha and no per-item time of its last state change, only the list-wide updated_at, which any later write moves, so the tip is recorded into the item: set --state dropped writes dropped_heads, each named branch mapped to its full object name, and leaving dropped clears it. The stop check retires a dropped branch only while its tip equals the recorded one, so a commit made after the drop is owed again. A dropped item with no tip recorded, as a hand edit leaves, retires nothing: failing towards owed keeps unpushed work visible. Comparing commit times with a stamp was set aside because an exact tip needs no clock and cannot be fooled by old committer dates.
