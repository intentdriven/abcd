---
id: dcn-2612050811506619
slug: a-branch-named-abcd-abcd-reserve-or-abcd
date: 2026-12-05
---
2026-12-05 — A branch named abcd, abcd/reserve or abcd/status (any case), or one below a record's branch under a reservation or status prefix (abcd/reserve/<id>/x, abcd/status/<holder>/x, and the same under abcd-reserved/ and abcd-status/), is left to a person to delete from their own terminal with git push origin --delete <name>, which the committed pre-push hook lets through. The shell guard refuses that delete to an agent and says so in its settle line, and the hook refuses a push that writes a name below a record's branch, since while one stands origin refuses that record's own branch. Grounds: no verb of abcd's writes or ends such a branch, so no record says whose it is, and deleting what the session did not create is a person's act. Reverse by dropping the BelowRecord and FolderClash case from the guard's branch check and the slash check from the hook.
