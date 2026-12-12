---
id: dcn-2612111810233313
slug: defer-refusing-an-agent-s-shell-writes
date: 2026-12-11
door: two-way
risk: low
reverse: "Record a later decision that adds a shell-write rule for record folders in a main checkout, and implement it in the guard registry with fixtures."
on_auto: true
---
2026-12-11 — Defer refusing an agent's shell writes into a record folder of a main checkout (a redirect, sed -i, cp, git mv): the guard's record rule covers only the host's file tools (Write, Edit, MultiEdit, NotebookEdit) and the record verbs. Grounds: the security review of iss-2612111035265445 named this route as the remaining mistake route by hand; the 32 files that motivated the issue came from the verbs, which this change closes, and judging every shell write's target needs the guard's command-path reading to resolve each written path, which is its own change. Deferred until the guard judges shell write targets by path; revisit if a stray record written by shell is found in a main checkout.
