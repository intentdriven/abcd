---
id: dcn-2612230037513028
slug: every-agent-of-a-session-keeps-what-it
date: 2026-12-23
on_auto: true
---
2026-12-23 — Every agent of a session keeps what it writes and later reads (a verifier's copy, a builder's commit messages, a release-gate stage's files) in a directory of its own per agent run under ~/.abcd.noindex/<root-sha>/, which the agent creates and its brief names; the session scratchpad keeps no such file, not even a copy the same turn makes and discards, because every agent of the session shares it. Grounds: two builders of one session overwrote each other's commit messages there on 23 Dec (iss-2612230031088372), and the same shared folder is the cause of iss-2609091829549814 and iss-2611040712338963; one place for all three keeps the ledger from landing three conventions for one hazard. This answers the private-directory ruling iss-2609091829549814 waited on, made with the technical facilitator on auto. Reverse it by a later decision that names another place, and amend the three records' remedies to match.

Amended by dcn-2612231137007899: a file for one lane's own work, such as a commit message, stays in that lane's worktree tier.
