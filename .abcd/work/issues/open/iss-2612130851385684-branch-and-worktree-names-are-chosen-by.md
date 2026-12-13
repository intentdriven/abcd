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
remedy: "Have abcd mint the name instead of the agent: ahoy worktree add takes the topic as a prefix and appends a short suffix that is unique by construction, from the same timestamp allocator record ids use (adr-45) plus a short tag for the account or machine, so the same topic on two accounts yields two names; and before making it, refuse a name origin already holds (one ls-remote of the exact ref, an explicit network act of this verb) or a peer's status branch reserves, naming the holder; the build, drain and land verbs then pass these names through unchanged"
---

Branch and worktree names are chosen by hand from a topic and a date (records-1213, docs-1212), and abcd ahoy worktree add checks only this machine's local branches (internal/core/ahoy/worktree/worktree.go, the refs/heads check), never origin's branches nor another account's or machine's; on 13 Dec both accounts working on abcd made a branch named records-1213 for different work, and the clash was caught only because one agent read the other's note before pushing. With several agents across accounts, machines and hosted sessions working at once, two pushes of the same name would mix unrelated work or be refused, and reservations, landings and notes that cite a branch by name become ambiguous. The person wants a new naming scheme that is unique by construction so any number of agents can work at the same time.
