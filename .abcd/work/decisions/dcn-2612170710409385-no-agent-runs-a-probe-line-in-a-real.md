---
id: dcn-2612170710409385
slug: no-agent-runs-a-probe-line-in-a-real
date: 2026-12-17
on_auto: true
---
2026-12-17 — No agent runs a probe line in a real shell outside a write-denying sandbox. A review agent's probe driver ran a delete of the home folder at 07:05 on 17 Dec, because it executed every line of its input in bash and one line held the payload in place of the harmless touch the brief asked for; the guard cannot see inside a script the driver feeds to a shell. From now on a brief that lets an agent run a shell probe requires it to run under sandbox-exec with a profile that denies every file write outside one scratch directory, to refuse any input line holding a delete, and to judge hazard lines only with abcd guard check, which runs nothing. Grounds: the brief's instruction alone did not hold, and a sandbox makes the same mistake harmless. Reverse it once abcd ships a probe runner that enforces the same limits itself.
