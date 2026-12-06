---
id: dcn-2612041849373561
slug: during-the-folder-transition-every-write
date: 2026-12-04
---
2026-12-04 — During the folder transition every write goes to the new name only, and the first write on a family read from its old name builds on the old tip, so the new branch carries the old history and no history is lost: a reservation act builds on the old tip while abcd/reserve/<id> is absent (pushParent), an announcement builds on abcd-status/<id> while only that name is listed, and the spot-check falls back to fetching abcd-spotcheck into the abcd/spotcheck tracking ref while origin holds no abcd/spotcheck, so its first push carries the old store. Where the new name already exists, writes build on it so each push stays a plain fast-forward. Grounds: the ruling asks for write-new read-both with nothing double-counted; carrying history keeps the hold chain's lease judgement and the store's records whole. Reverse by dropping the legacy branches in pushParent, statusTip and spotcheck fetchTracking.
