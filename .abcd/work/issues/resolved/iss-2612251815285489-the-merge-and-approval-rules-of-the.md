---
schema_version: 1
id: "iss-2612251815285489"
slug: "the-merge-and-approval-rules-of-the"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "building the GitHub settings guard rule, 2026-12-25"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/merge.go"
remedy: "The guard reads a short cluster led by -i as the flag it ends in, wherever it reads a gh api call's words."
resolution: "The guard reads a gh api cluster led by -i as the flag behind it for the endpoint, the method and the field, and walks the flags of gh pr merge as gh does."
impact: fix
---

The merge and approval rules of the shell guard read a command's words as gh's flag parser does. In a gh api call, a short cluster led by -i is read as the flag it ends in, so the endpoint, the method and the field are read written that way. In a gh pr merge call, the value of a flag is that flag's value, and -R in a short cluster names a repository.

A merge by the REST route is refused while facilitator.mode is human, an approving review in every mode, and a merge that names its repository whatever this checkout's mode says. `gh pr merge --disable-auto` stays allowed, and so does a call that neither merges nor approves.
