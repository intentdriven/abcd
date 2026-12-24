---
schema_version: 1
id: "iss-2612231749570558"
slug: "a-person-on-ubuntu-where-an-ordinary"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/needs/judge.go"
remedy: "First, needing no decision: the launch's refusal names the folder, and `abcd needs register` names every refused folder at once; a link's target is still only described. Then, with a new decision replacing \"every other group stays refused\", and a security review: in `Rule.writable`, also admit a path with no write bit for others whose group is its owner's private group (fsutil's check), where this account owns it; group 0 stays refused. Settle iss-2610120640454742, the same rule at the worktree store, with it. Tests, seen failing first: a 0775 folder of a one-member group is admitted; two members, unread members, group 0 and a foreign owner are refused."
---

A person on Ubuntu, where an ordinary account has a group of its own and a umask of 002, can be refused a harness (`abcd drain --drive`) or a tool (`abcd needs register`) in a folder that an installer made there, as a folder others can write. `Rule.writable` admits a group write bit only for macOS's admin group, although abcd admits exactly such a one-member group for its own home and for the status line's program. The refusal is written: dcn-2609300000000023 and dcn-2609300000000024 refuse every other group, and two tests pin it. Neither decision weighed a group with one member. The launch's message names the program and not the folder. The umask is documented; the mode of the installer's folder is inferred. Read in the code; nothing was run on Linux.

Added 24 December 2026: one more place: `driveOwnFolder` (`internal/surface/cli/drain_drive.go`) refuses `.abcd/.work.local/logs` when its group can write. With a umask of 002, a script or agent that makes this folder first makes it so. The drive then keeps no log and no list of what it hands back, and says only that the log could not be opened. The reason given is macOS's shared group. Decide it together with the rule here, use fsutil's test for a one-member group, and name the cause. A test pins mode 0770 as refused. Read in the code.
