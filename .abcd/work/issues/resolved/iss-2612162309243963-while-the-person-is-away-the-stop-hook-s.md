---
schema_version: 1
id: "iss-2612162309243963"
slug: "while-the-person-is-away-the-stop-hook-s"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "away run, 16 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Let a branch be marked not owed without deleting it: a checklist item set to dropped whose owner refs name branch:<name>, or a decision naming the branch, takes it out of the owed set, and the stop names it once as dropped rather than owed. Also stop reading the HEAD reflog of a main checkout two or more sessions share as proof of ownership; rely on the created-branch record and recent authorship there."
resolution: "the owed reading leaves out a branch a dropped checklist item names while its tip is the one the drop recorded, and every stop, blocked or allowed, names each such branch still unpushed once with its count of commits not pushed; in a shared main checkout the HEAD reflog is no longer read as proof of ownership"
impact: fix
resolved_by:
  commit: "1da7d13683"
---

While the person is away, the stop hook's owed-work reader keeps naming branches a session has recorded as superseded (the drivetui-mb stack, by dcn-2612162300243585), and after two wakes it refuses to release the stop at all, though the only act that would clear them, deleting the branches, is the person's. Two causes: a branch counts as the session's own when the main checkout's HEAD reflog ever moved onto it (internal/core/autonomy/owedread.go reflogBranches), so a peer session's old checkouts in a shared main checkout read as this session's work; and nothing an agent may do marks a branch as not owed. The session can only repeat itself every turn. <!-- record-lint: forward-looking -->

## Grounds

- pursued: an away session that drops a superseded branch on its checklist is no longer held for it; a stop that still names such a branch as Next, or a peer's reflog-only branch in a shared main checkout read as owed, would show it wrong
