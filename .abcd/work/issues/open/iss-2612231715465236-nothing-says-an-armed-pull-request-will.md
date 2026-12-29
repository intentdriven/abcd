---
schema_version: 1
id: "iss-2612231715465236"
slug: "nothing-says-an-armed-pull-request-will"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/land.go"
remedy: "When a pull request is armed, and again before a full run starts, test-merge it with the branches reserved or waiting on this computer and name each pair that conflicts, with its files."
---

Nothing says that an armed pull request will conflict with branches that wait on the same computer. On 23 December 2026 a pull request entered the merge queue while four finished or nearly finished branches, a release bundle among them, held a change at the same place of one issue record. It was found by chance, a few minutes before a full run of two hours, by test-merging each waiting branch against each open pull request with `git merge-tree` (about 2 minutes, measured). A receipt and a full run are bound to one commit, so a bundle that meets such a conflict after its full run has to repeat the run. iss-2609211105010877 asks for a warning when a lane claims a file that another branch changes; this is the later moment, when a merge is about to make the conflict real. Any project where several branches wait to land has the same.

## Note, 25 December 2026, twenty-fourth round

Before a joint landing one session test-merged nine pairs among five branches to see that no merge brought an already closed issue back as open, about 10 minutes (estimate); a builder wrote a script to show that the merge held each side's changes and nothing else, and another to join four records changed on both sides, about 15 minutes (estimate). The command asked for here should also name a record that would stand in two status folders, and what a merge commit changes beyond its two sides.
