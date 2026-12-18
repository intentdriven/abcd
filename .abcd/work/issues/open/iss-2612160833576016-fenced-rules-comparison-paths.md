---
schema_version: 1
id: "iss-2612160833576016"
slug: "fenced-rules-comparison-paths"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "lab-261216075545-ba88380, step 1 of spc-2610161751056096"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md"
remedy: "In step 19, set aside the launch's temporary folder, and the plan agent's data path in either spelling, from / and relative to the repository's root, before comparing, with a test for each and one asked from a folder below the root. Before that, find why a fenced opencode answered from / in the lane, and try whether a path rule matches the same file inside the fence and outside."
---

The comparison of opencode's permission rules inside and outside the fence sets aside only the paths of its data folders, and two more differ on every launch: the temporary folder's, and the plan agent's data path. opencode spells that one relative to the root of the repository it was asked in, and from / where it was asked in no repository, both seen outside the fence. Asked inside the fence, in the lane's worktree, it came back from / as well. The cause was not isolated. One difference is known: that question ran with the made-up ~/.gitconfig there and refused, which ends every git command (iss-2612160833567499), while whole fenced sessions, given another git settings file, named the files they read and edited from the lane's root, as unfenced ones did. Only roots were asked; a folder below one was not. Compared as the spec says, every launch would be refused.

If opencode matches a person's path rule against that root, the same rule could cover other files inside the fence than outside, and a comparison of the listed rules would not show it. That was not tried. Nothing is built yet.
