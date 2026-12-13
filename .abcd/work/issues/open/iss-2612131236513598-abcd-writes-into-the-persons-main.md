---
schema_version: 1
id: "iss-2612131236513598"
slug: "abcd-writes-into-the-persons-main"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/checkoutff.go"
remedy: "When the drive is started in a main checkout, make or reuse a base worktree of its own in the machine-scoped store and fast-forward that, never the main checkout, keeping only its gitignored local tier (index, state, logs) in the main checkout; test that a drive started in a main checkout leaves its HEAD, index and tracked files exactly as they were."
---

A drive started in the main checkout fast-forwards that checkout. The product thinker ruled on 13 Dec 2026 that a drive is started from the repository's main checkout but never works in it, and that the main checkout holds only changes the person made themselves. At v0.19.0 the drive keeps to that in every way but one: after the yes and before its first move it fast-forwards the checkout it was started in to origin's tip where that is safe (internal/core/implement/loop/checkoutff.go; commands/drain.md, the fast-forward paragraph). In a main checkout that moves tracked files under every session working there. Two other writes are already kept out: a drive with an origin remote keeps each hand-back as a note under the home directory rather than in the checkout (commands/drain.md, the hand-back section), and since iss-2612111035265445 the record writers refuse an agent's session in a main checkout whatever the session count. The untracked decision record an agent left in this repository's main checkout on 9 Dec predates that refusal.

Related: iss-2612131638030281, a drive ended when the main checkout was fast-forwarded to reviewed origin/main under the hooks it held (13 Dec 2026, 15:56:55Z); which fast-forward did it is unconfirmed.
