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
remedy: "Say, before a commit whose Assisted-by names a model the branch does not hold yet, which reviewer models remain; or have the review rule judge by commit, so that each commit is read by a model that did not write it. Whichever is chosen, abcd land should check reviewers against writers for each commit the branch adds to the default branch, once when a review is recorded (--record-review) and once more just before arming, and should refuse, listing the commits concerned; where a commit holds another model's wording, it declares that model as well"
---

Nothing warns that a commit by a second model, a merge included, changes which models may review a branch. The rule is that no model reviews its own writing. The build loop applies it to a lane as a whole: internal/core/implement/loop/reviewers.go takes a reviewer whose model differs from every writer's, and hands the lane back where no class is left. For a branch made by hand, abcd land records the reviewers' models and reads the commits' Assisted-by lines for the pull request's body (internal/core/landing/prbody.go) and for the builder's name on the review sheet (internal/core/landing/sheet.go), and compares no reviewer with them, so neither the commit nor the landing says that the set of allowed reviewers has shrunk. On 24 December one merge of main, committed by a second model on a branch that a single model had written, left the branch with no reviewer once the third model was out of credit; the same merge had to be made again on a new branch by the first model. Several other branches of that evening waited for a person's choice for the same reason. The first two reviews of pull request #2247 did not read its change in one piece: they took it commit by commit, dividing the commits according to the model behind each. It was established afterwards that the review rule does not allow this. The branch was rebuilt, and the new one was reviewed in its entirety. Whether the writer's model may review at all is the setting itd-2612100550191217 proposes; this is the missing warning, and the choice between judging by branch and judging by commit.

## Note, 25 December 2026

The missing comparison let a receipt through: `abcd land --record-review` recorded a passing pair for a branch whose reviewers' model is named in the `Assisted-by:` trailers of seventeen of its commits. A build lane refuses such a reviewer. The person's ruling is that no model that wrote any of a change reviews it (dcn-2612230812482298). The trailers also do not show every writer: where a coordinating session supplies finished wording and another agent commits it, the trailer names only the agent that committed. So the comparison in the remedy needs that second model named on the commit, for instance by a further `Assisted-by:` line, and commands/land.md and the briefs of committing agents have to ask for it. Test, failing first: a pair from a model that one commit of the branch names is refused, that commit named; the same pair over a branch no commit of which names it is recorded. The setting itd-2612100550191217 proposes would decide where the refusal applies.

## Note, 25 December 2026, twenty-third round

Two further needs came up on this day. Sessions found out who had written a branch by reading its trailer lines by hand, and on two branches only after the reviews, which then did not count (estimated cost several hours, with the rebuilds). Asked for: one command that lists the models a branch's commits name and the reviewer models still open to it, and the same lines in `abcd land --review-brief`, so that they are read before a reviewer is chosen and before a full run.

The trailers miss a second writer whose text another agent commits: a brief, a coordinating session's message or a reviewer's proposed replacement. Since that afternoon about ten branches were rebuilt for this, each with several hundred to over a thousand such words (reported). A script written by hand compared the added sentences with the session transcripts. Asked for: abcd runs that comparison itself, from its transcript store, ahead of recording a review, and briefs and review returns that state the fault and what must hold, with no sentence offered for pasting. Test, failing first: a commit that adds a sentence found in another model's stored message is listed with that model.

## Note, 25 December 2026, twenty-fourth round

Four reports of one evening describe separate hand-written scripts for finding text taken over from a brief, a message or a review, and one shared copy exists in two versions. One script reported nothing on a text in which a run of 15 words was then found, at the cost of another commit and another round of gates (about 20 minutes, estimate). Another takes 3 to 5 minutes a run over about 46,000 stored hand-overs and reports the same hits each time. Asked for as well: the command keeps which hits have been judged, and runs before a review is recorded.
