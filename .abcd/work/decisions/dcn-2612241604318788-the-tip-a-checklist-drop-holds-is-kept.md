---
id: dcn-2612241604318788
slug: the-tip-a-checklist-drop-holds-is-kept
date: 2026-12-24
door: two-way
risk: low
reverse: "Write the tip into the item again and move the tips in the new file back on the next write"
on_auto: true
---
2026-12-24 — The tip a checklist drop holds is kept in a file of its own beside the checklist, not in the item (iss-2612241552008275). This amends only the clause of dcn-2612162357258032 that writes dropped_heads into the item; its rule stands: a drop holds only while the branch tip is the one recorded at the drop, and anything else counts as owed. Grounds: v0.19.0 and v0.19.1 refuse a list that carries the field, so one dropped item hides the whole list from them, and their add then replaces it with a new one, which loses every item. v0.19.2 does not read the new file, so that release sees a dropped branch as owed once more and is able to put the field back. While the person is away that can hold a session's stop over the branch again, the fault iss-2612162309243963 fixed, until the abcd in use is newer; that costs less than a lost list, and that release already stands on the same side when no tip is recorded. The new file passes the same checks as the list and the same guard refusal; a field found in the list moves to it on the next write; a tip already in it is never replaced by one from the list. Set aside: leaving the field and asking everyone to update, since an installed release cannot be made to; a new schema name, which the same releases refuse as a whole; and a reader that accepts unknown keys, which invariant 24 forbids and which would not reach a release already out
