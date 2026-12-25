---
schema_version: 1
id: "iss-2612240932365290"
slug: "commands-disembark-md-does-not-tell-a"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/disembark.md"
remedy: "Change the page only. In the scope section of `commands/disembark.md` say: the graveyard names local branches not merged into the default branch, pushed or not; rename a branch whose name should stay with you, or pack a fresh clone, which has neither these branches nor files git ignores. Point to that sentence where the graveyard is described. Test, failing first: a page test finds the sentence in the scope section."
---

`commands/disembark.md` does not tell a person that a lifeboat names branches which exist on their computer alone. `abcd disembark pack` writes the name of each local branch that is not merged into the default branch (at most 500) into `graveyard/archaeology.json`, whether or not it was ever pushed (`gvUnmergedBranches`). The page lists `unmerged branches` as evidence and stops there. Its section on scope says that a lifeboat is meant to be shared, that ignored files stay out for that reason, and that ignored records travel all the same, so a person can move those first. Somebody who relies on that section would want to know about the branches as well. Packing is rare, and few branch names tell anything. Read in the code and the page; not tried.
