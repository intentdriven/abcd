---
schema_version: 1
id: "iss-2612260721514456"
slug: "a-cut-off-judgement-leaves-its-replay"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "review of the delete proof's time limit"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/patches.go"
remedy: "before making a replay folder, remove this account's abcd-replay-* folders in the temporary folder that are more than an hour old, which outlasts any judgement"
---

A replay folder can be left in the computer's temporary folder when abcd's process ends while a merged judgement is at work. The judgement makes a folder named abcd-replay-* (replayRepo) and removes it when it returns. It does not return where the host kills the guard's hook, where a person interrupts a command that judges branches, or, in a delete proof, where stopping git takes longer than the second the judgement is given before the prover's deadline, since the hook then answers and exits. The folder holds a small configuration, a pointer to the judged repository's objects and the objects the replays wrote that the repository does not already hold, which can include file contents of the repository. The account that made it alone can read it. It grows with the number and size of the files the replays merge, holds no work, and nothing reads it again. Nothing in abcd removes it today: it stays until the system clears its temporary folder, where it does, or a person deletes it.
