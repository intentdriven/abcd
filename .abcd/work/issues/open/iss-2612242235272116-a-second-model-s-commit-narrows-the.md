---
schema_version: 1
id: "iss-2612242235272116"
slug: "a-second-model-s-commit-narrows-the"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "landing the token plans, 24 December 2026"
origin: researcher-authored
production_mode: hand-written
decision_needed: "For the product thinker, whose accepted wording it would change (itd-2610301750162657): today no model that wrote any part of a change may review it. May the rule instead judge by commit, so that a model that wrote one commit may review the commits another model wrote? The warning needs no ruling."
found_at: "internal/core/landing/prbody.go"
remedy: "Say, before a commit whose Assisted-by names a model the branch does not hold yet, which reviewer models remain; or have the review rule judge by commit, so that each commit is read by a model that did not write it"
---

Nothing warns that a commit by a second model, a merge included, changes which models may review a branch. The rule is that no model reviews its own writing. The build loop applies it to a lane as a whole: internal/core/implement/loop/reviewers.go takes a reviewer whose model differs from every writer's, and hands the lane back where no class is left. For a branch made by hand, abcd land records the reviewers' models and reads the commits' Assisted-by lines for the pull request's body (internal/core/landing/prbody.go) and for the builder's name on the review sheet (internal/core/landing/sheet.go), and compares no reviewer with them, so neither the commit nor the landing says that the set of allowed reviewers has shrunk. On 24 December one merge of main, committed by a second model on a branch that a single model had written, left the branch with no reviewer once the third model was out of credit; the same merge had to be made again on a new branch by the first model. Several other branches of that evening waited for a person's choice for the same reason. The first two reviews of pull request #2247 did not read its change in one piece: they took it commit by commit, dividing the commits according to the model behind each. It was established afterwards that the review rule does not allow this. The branch was rebuilt, and the new one was reviewed in its entirety. Whether the writer's model may review at all is the setting itd-2612100550191217 proposes; this is the missing warning, and the choice between judging by branch and judging by commit.
