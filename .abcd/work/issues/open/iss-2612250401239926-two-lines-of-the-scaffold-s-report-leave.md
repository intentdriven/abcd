---
schema_version: 1
id: "iss-2612250401239926"
slug: "two-lines-of-the-scaffold-s-report-leave"
severity: "nitpick"
category: "ux"
source: "impl-review"
found_during: "code reading of branches before they landed, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/scaffold.go"
remedy: "Say in the second choice to commit first, and say in the branch note to correct the name in the own workflow as well. Tests read both sentences."
---

Two lines of the scaffold's report leave out a step. The second choice for a left-over auto-release.yml runs `abcd launch scaffold --confirm`, which overwrites hand-edited files, and does not say to commit first. The note on a guessed default branch does not say to correct the name in the repository's own workflow too, where the person has pasted it.
