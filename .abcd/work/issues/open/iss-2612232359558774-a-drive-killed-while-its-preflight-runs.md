---
schema_version: 1
id: "iss-2612232359558774"
slug: "a-drive-killed-while-its-preflight-runs"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "the review round of the drive's wait for free disk space"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/preflightcheckout.go"
remedy: "keep a lock file in each preflight directory for as long as its drive uses it, and have a drive's start remove the directories whose lock file is there and free and prune their worktree registrations; a directory with no lock file is left alone, since a live drive of an earlier abcd holds none"
---

A drive killed while its preflight runs leaves that preflight's checkout under preflight-checkouts in abcd's home, and its linked worktree registered in the repository, and nothing removes either by itself. The folder is one for every checkout and repository on the account, its names are random and record no owner, and the drive lock is per checkout, so a starting drive cannot prove that a checkout there belongs to no live drive. Each one holds a whole working tree, so what is left counts against the free space a drive waits for.
