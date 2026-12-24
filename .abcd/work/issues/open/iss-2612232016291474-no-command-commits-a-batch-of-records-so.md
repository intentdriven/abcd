---
schema_version: 1
id: "iss-2612232016291474"
slug: "no-command-commits-a-batch-of-records-so"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/work/issues"
remedy: "Add one command that takes record ids and a message, checks that only those records changed, runs the outbound and record checks, writes the `Refs:` lines, commits and prints the message back."
---

No command commits a batch of records, so the same steps are run by hand for every batch: the outbound check on the message and the texts, record-lint, issue-drift, a `Refs:` line for each id in lines of a legal length, a look that no other file changed, the commit, and reading the message back. By the evening of 23 December 2026 one review session had done about 20 such batches, five of them after 17:00, at about 2 minutes each with a script of its own (estimate); before the script it had doubled a trailer in four commits. `abcd capture` files one record per call (iss-2611101320265526), which covers the filing and not the commit. Any project that keeps its ledger in the repository has the same.

## Note, 24 December 2026, tenth round

Seen again: after a merge of main, 36 notes, six new issues, four decisions and two closed issues were committed in groups, each needing the changed records collected, every issue named in `Refs:` lines, four checks and a commit of those files alone: about 10 minutes with scripts of the session's own (measured by the commits, 09:31 to 09:37, and the preparation).
