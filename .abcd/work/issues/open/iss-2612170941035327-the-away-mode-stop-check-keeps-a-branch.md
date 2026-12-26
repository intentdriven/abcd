---
schema_version: 1
id: "iss-2612170941035327"
slug: "the-away-mode-stop-check-keeps-a-branch"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "2026-12-17 away run, stop check on keepauto-1217"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owed.go"
remedy: "Let the session mark a branch it created as superseded by another branch it names, under conditions that keep owed work owed: the named successor exists, is the same session's own, and is itself pushed or still owed; the mark is bound to the superseded branch's head, so a later commit owes it again; it never covers a branch holding commits the successor does not reach unless the stop names those commits to the person; and it never releases a reservation renewal. A branch so marked leaves the owed list (and the set-has-not-moved fingerprint) and stays listed for abcd sweep. The existing hand-back for an unpushed branch under --hold-pushes (internal/core/autonomy/owed.go) is the model to follow."
---

The away-mode stop check keeps a branch the session created on its owed list until the branch is deleted, and has no way to let go of one a later branch superseded: keepauto-1217, replaced by keepanswer-1217 on 17 Dec, held the stop for every wake while its deletion was queued for the person, whose act a delete of a worktree with local-tier files is, and the check then refused to release a wake because the set had not moved.

## Note, 26 December 2026

One more case of this shape. Six attempts in succession to end a turn were answered with a superseded branch as the thing to act on next, though nobody meant to send it anywhere. Its checklist item stood at `waiting`, and that state alone keeps a branch owed: `dropChecklisted` (`internal/core/autonomy/owedread.go`) retires no branch that a working or waiting item names.
