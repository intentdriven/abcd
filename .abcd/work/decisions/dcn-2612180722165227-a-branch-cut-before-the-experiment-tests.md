---
id: dcn-2612180722165227
slug: a-branch-cut-before-the-experiment-tests
date: 2026-12-18
on_auto: true
---
2026-12-18 — A branch cut before the experiment tests' PATH fix (35f6c1a511, iss-2612172205153891) runs its preflight with every opencode folder off PATH, even now the fix is on main, extending dcn-2612172205510227 to such branches; its exclusion still holds, so a branch that changes internal/core/runner or internal/core/experiment merges main first rather than take the route. Grounds: on 18 Dec depbot-1216's preflight on the plain PATH failed eleven experiment tests that the operator's own opencode install answered, the same failure the fix removes, while its change touches nothing there; the merge queue tests each branch merged with main, where the fix holds. Reverse it by merging main into the branch, after which the plain PATH applies.
