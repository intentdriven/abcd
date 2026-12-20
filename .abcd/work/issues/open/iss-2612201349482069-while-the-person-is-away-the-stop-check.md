---
schema_version: 1
id: "iss-2612201349482069"
slug: "while-the-person-is-away-the-stop-check"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "away run, 20 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "When the local head is ahead of the pull request's head and already contains the base tip, owe the push of that head (gated by its preflight as the preflight item is) instead of a conflict to resolve"
---

While the person is away, the stop check owes a pull request the forge reports as conflicting (DIRTY) a merge and resolution even when the local branch head already holds the base tip, merged cleanly, and only the push is left, waiting on that head's preflight. It then counts the item as not moving and, after two wakes, refuses the turn's end, though the session cannot move it until the preflight ends. Seen on 20 Dec with a branch whose two merge bases made the forge's merge conflict while git's own merge was clean.
