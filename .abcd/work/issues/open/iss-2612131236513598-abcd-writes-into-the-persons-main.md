---
schema_version: 1
id: "iss-2612131236513598"
slug: "abcd-writes-into-the-persons-main"
severity: "major"
category: "process"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/drain.md"
remedy: "Make the main checkout read-only to abcd apart from its gitignored local tier: the drive, started there, makes or reuses a base worktree of its own in the machine-scoped store, fast-forwards and writes its hand-back records only there and lands them through a pull request, and the record writers refuse a main checkout whatever the session count, naming the worktree command; the main checkout is never fast-forwarded or written by abcd."
---

abcd writes into the person's main checkout. The product thinker ruled on 13 Dec 2026 that a drive is started from the repository's main checkout but never works in it, and that the main checkout holds only changes the person made themselves. v0.19.0 breaks both. abcd drain --drive fast-forwards the checkout it was started in before its first move (commands/drain.md, after the yes), and a trust-rule hand-back writes its decision_needed marker, or a promotion into a draft intent, into that checkout's ledger, uncommitted. The record writers (capture, intent, decide, spec close) refuse a main checkout only when two or more live sessions started in it, so with one session they write there: an agent's abcd decide on 9 Dec left an untracked decision record in this repository's main checkout that is still there on 13 Dec.
