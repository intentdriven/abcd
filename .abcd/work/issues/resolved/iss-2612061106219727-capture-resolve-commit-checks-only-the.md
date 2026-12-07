---
schema_version: 1
id: "iss-2612061106219727"
slug: "capture-resolve-commit-checks-only-the"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "release cut of 6 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture"
remedy: "Have capture resolve check that the stamped commit is reachable from HEAD as it writes (git merge-base --is-ancestor), refusing with the RS003 wording and naming the branch that holds it, so the stamp waits until the fix is merged in."
resolution: "capture resolve now refuses a --commit stamp that names no commit in the repository, or that HEAD does not reach, naming the branches holding it; an embargo store's ledger needs the commit to exist only, and a ledger in no repository keeps the shape check"
impact: fix
---

capture resolve --commit checks only the shape of the sha it stamps, so a record resolved on one branch by a commit that sits on another (here the loop race job's fix, not yet merged) is written cleanly and refused only an hour later by RS003 at preflight, or at CI, on every branch that carries the record.
