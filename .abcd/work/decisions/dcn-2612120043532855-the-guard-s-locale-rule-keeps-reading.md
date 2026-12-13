---
id: dcn-2612120043532855
slug: the-guard-s-locale-rule-keeps-reading
date: 2026-12-12
on_auto: true
---
2026-12-12 — The guard's locale rule keeps reading every word after a command the line does not fix as a possible locale assignment, so a rare line such as an argument LANG=x after a program held in a variable is refused. Grounds: the guard cannot tell that line from one that hands the variable's command a non-UTF-8 locale, the rule is a mistake filter (adr-42) that errs toward a block the agent can rewrite, and the line is not a common shape. Reverse by stopping an unfixed command's marked range at the next fixed arrival and accepting that bypass as a stated limit.
