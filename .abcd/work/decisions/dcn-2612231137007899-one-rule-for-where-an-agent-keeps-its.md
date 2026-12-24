---
id: dcn-2612231137007899
slug: one-rule-for-where-an-agent-keeps-its
date: 2026-12-23
door: two-way
risk: low
reverse: "Restore the same-turn scratchpad exception in the texts that give the rule and in the two tests that hold them."
files: ["AGENTS.md", "internal/core/rules/defaults/rules.json", ".abcd/development/intents/disciplines/itd-193-a-verifier-works-on-a-copy-no-agent.md"]
on_auto: true
---
2026-12-23 — One rule for where an agent keeps its files, amending dcn-2612230934389990. A file for one lane's own work, such as a commit message, stays in that lane's worktree tier, .abcd/.work.local/, which only that agent uses and which the SCRATCH rule already allows. Anything else an agent writes to read back itself, such as a copy it tests on or a release-gate stage's files, goes in a directory it makes for itself under ~/.abcd.noindex/<root-sha>/, never in the host's shared scratchpad, not even for one turn: the exception for a copy the same turn makes and discards is withdrawn. What a later turn or session reruns or reads stays where it already goes, the main checkout's local tier or a directory under ~/.abcd.noindex/. Grounds: every agent a session starts shares that one scratchpad, so a file kept there for a single turn can still be overwritten by another agent running at the same time (iss-2609091829549814, iss-2611040712338963, iss-2612230539037074).
