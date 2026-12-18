---
id: dcn-2612172205510227
slug: until-the-experiment-tests-path-fix
date: 2026-12-17
on_auto: true
---
2026-12-17 — Until the experiment tests' PATH fix (iss-2612172205153891) is on main, this account's preflights run with every opencode folder taken off PATH. Grounds: the three experiment failures come from the operator's own opencode install answering the tests, not from the changes under test (they pass with it off PATH and on CI, where none is installed), and they held every preflight on this machine. A branch that changes internal/core/runner or internal/core/experiment does not take this route and waits for the fix. Reverse by running preflights with the plain PATH once the fix merges.
