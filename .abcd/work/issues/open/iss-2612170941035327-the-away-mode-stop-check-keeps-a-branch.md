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
remedy: "Let the session mark a branch it created as superseded by another branch it names (a checklist item in the dropped state with --owner-ref branch:<name> and a superseded-by line, or a verb of its own), and have the owed check leave such a branch out of the owed list while still listing it for abcd sweep."
---

The away-mode stop check keeps a branch the session created on its owed list until the branch is deleted, and has no way to let go of one a later branch superseded: keepauto-1217, replaced by keepanswer-1217 on 17 Dec, held the stop for every wake while its deletion was queued for the person, whose act a delete of a worktree with local-tier files is, and the check then refused to release a wake because the set had not moved.
