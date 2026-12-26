---
schema_version: 1
id: "iss-2612250406418261"
slug: "where-a-repository-keeps-its-records-out"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "build of iss-2612232149566399 step 1"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/occupancy/occupancy.go"
remedy: "Decide, as a refinement of dcn-2612111200395493, whether an agent may write records in a main checkout whose ignore rules keep them out of git; if so, admit exactly that case in the record writers rule, the count of live sessions still holding."
refines: [iss-2612232149566399]
---

Where a repository keeps its records out of git, as setup with public visibility does, an agent cannot file, resolve or decide anything. A linked worktree would lose the record, so the write is refused there (iss-2612232149566399, step 1), and a main checkout is refused to every agent, so each record is a command the person types at their own terminal. Builds and drains are refused at their start for the same reason.
