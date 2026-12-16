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
---

While the person is away, the stop hook's owed-work reader keeps naming branches a session has recorded as superseded (the drivetui-mb stack, by dcn-2612162300243585), and after two wakes it refuses to release the stop at all, though the only act that would clear them, deleting the branches, is the person's. Two causes: a branch counts as the session's own when the main checkout's HEAD reflog ever moved onto it (internal/core/autonomy/owedread.go reflogBranches), so a peer session's old checkouts in a shared main checkout read as this session's work; and nothing an agent may do marks a branch as not owed. The session can only repeat itself every turn.
