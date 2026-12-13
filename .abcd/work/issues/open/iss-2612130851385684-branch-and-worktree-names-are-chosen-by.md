---
schema_version: 1
id: "iss-2612130851385684"
slug: "branch-and-worktree-names-are-chosen-by"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "v0.19.0 release cut, cross-account coordination"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/worktree.go"
remedy: "Have abcd mint the name instead of the agent: ahoy worktree add takes the topic and appends a suffix unique by construction, built from the time-and-random part adr-45's allocator gives record ids plus an opaque per-account tag kept in abcd's home (random, never a login or hostname, so two accounts on one machine differ); it stays offline, since a unique suffix needs no origin check; a print-only form of ahoy worktree add (mint and print the name, make nothing) gives a host or hosted session that names its own branch the same name; and the CONCURRENCY rule in .abcd/rules.json and commands/ahoy.md change to say an agent passes a topic, not a name"
---

Branch and worktree names are chosen by hand from a topic and a date (records-1213, docs-1212), and abcd ahoy worktree add checks only this machine's local branches (internal/core/ahoy/worktree/worktree.go, the refs/heads check), never origin's branches nor another account's or machine's. On 13 Dec both accounts working on abcd made a branch named records-1213 for different work, and the clash was caught only because one agent read the other's note before pushing. A second push of the same name is refused as non-fast-forward unless forced, so the harm is a refused push, a rename after the fact, and reservations, landings and notes that cite a branch by name becoming ambiguous; with several agents across accounts, machines and hosted sessions it recurs. The person wants a naming scheme that is unique by construction so any number of agents can work at the same time.

Related: iss-2611161232540905 (a reservation records no branch, so a peer's branch cannot be checked against it today) and itd-2609091014076309 (the worktree store, shipped with no collision rule). The build and drain lanes are not affected: the implement loop mints their branches itself as `build/<run-id>-lane-<n>` (internal/core/implement/loop/lane.go, BranchPrefix and laneName), and a run id is run- plus sixteen digits drawn by the allocator that mints record ids (freeRunID in loop.go, which redraws only on a collision on this machine), so lane names are unique with overwhelming probability, though two accounts starting a run in the same second could still draw the same one; the per-account tag below would close that for lanes too. The gap is the worktrees an agent or a person names by hand with ahoy worktree add, and branches a host or hosted session names for itself.
