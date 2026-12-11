---
id: dcn-2612111200395493
slug: an-agent-session-never-writes-records-in
date: 2026-12-11
door: two-way
risk: low
reverse: "Record a later decision that lets an agent session write records in a main checkout under a stated condition, and rewrite the remedy of iss-2612111035265445 to match, citing this decision."
on_auto: true
---
2026-12-11 — An agent session never writes records in a repository's main checkout, and neither does a drain. The person has ruled that agents and drains do all record writing in a linked worktree, so every record writer (capture, intent, decide, spec close and the index generator) refuses an agent session's write in a main checkout whatever the live-session count, and the guard refuses the host's file tools there the same way. The override iss-2610240859590333 asked for, for a person working alone, stays, narrowed to the person's own hand use at their terminal; no agent may take it. This refines iss-2610240859590333, whose resolution refuses only from two live sessions up, and fixes the remedy of iss-2612111035265445. Grounds: on 9 and 10 December lone agent sessions left 32 uncommitted record files in the main checkout under the two-session threshold, and the ruthless review of records-1211b found that the capture's first remedy removed the person-alone override without citing the record that granted it.
