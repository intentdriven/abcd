---
schema_version: 1
id: "iss-2610141706070227"
slug: "the-wait-flag-one-line-help-of-abcd"
severity: "nitpick"
category: "documentation"
source: "agent-finding"
found_during: "v0.14.1 release review, docs-currency-reviewer (Opus), content commit 74165cf97"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Extend the flag summary to: and no other go test -race run, make preflight or earlier waiter is live, under any account."
related_intents: [itd-2611112035301804]
resolution: "The --wait flag's one-line help adds what it omitted and the long help and commands/implement.md already say: make preflights and waiters of any account, memory pressure and the account's hold also keep the first gate shut, and the gate refuses while the disk is below its floor. It points to the long help for the full rule."
impact: fix
---

The --wait flag one-line help of abcd implement load says it waits until the load is below the wait limit and no other go test -race run is live; the gate also stays shut while any account make preflight or an earlier waiter is live, as the command Long help and commands/implement.md say.
