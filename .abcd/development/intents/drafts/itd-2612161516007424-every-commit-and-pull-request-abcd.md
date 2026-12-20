---
id: itd-2612161516007424
slug: every-commit-and-pull-request-abcd
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-166, itd-2611101419006280]
refines: [itd-91]
related_intents: [itd-2612161234177016, itd-2612131636505927, itd-2611150636483483, itd-2612161516081322, itd-2612161516090811]
related_adrs: [adr-43, adr-2612100728170293]
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# Every commit and pull request names the model that served each role

## Press Release

> Every commit and pull request abcd writes names the model that served each role. When abcd builds a change, its commit carries one line for the builder and one for each reviewer, naming the model that actually answered, and marking a model the route could not confirm as asked for rather than served. The pull request gathers those lines into one list, so anyone reading it sees which models wrote the change and which judged it, without opening a run record. Which model meets each class stays the person's own setting; the commit and the pull request show what that setting turned out to be, role by role.

## Why This Matters

> The product thinker ruled on 16 December that the model actually used is recorded on every commit, for the build and for every review, and on the pull request (dcn-2612161515497836). The same ruling made the map from abcd's classes to real models the person's own setting, so two people running the same roster can build and review with different models; the commit is where a reader learns which ones ran.
>
> Today the run record already holds both sides of each call, the model asked for and the model that answered (itd-166). A lane's landing commit names the models its receipts reported as `Assisted-by:` lines, with no role beside them (`landingAssisted` in `internal/core/implement/loop/capdefer.go`), and the pull request body gathers those lines once each (`composeBody` in `internal/core/landing/prbody.go`). A reader cannot tell from either which model built the change and which reviewed it, and a reviewer's model does not reach the commit at all.

## Mechanism

> We expect per-role model lines on commits and pull requests to be accurate because they would be copied from the run's own receipts, which the dispatching layer already builds from what each route returned (itd-166), rather than from anything a model says about itself. This would be shown wrong if, over thirty lane commits, the model a commit names for a role differed from the served model in that role's receipt in more than one, or if a host-route role's model were ever written as served rather than asked.

## Scope Conditions

- Commits and pull requests abcd composes or lands: build and drain lanes, their records commits and the pull requests abcd opens, and also every branch landed through `abcd land` with a recorded review receipt, whoever wrote its commits (widened on 18 December, when the person noted that the models reviewing a host session's commits had stopped being recorded anywhere a reader of the commit or pull request sees). A commit a person writes by hand with no abcd review behind it keeps the single `Assisted-by:` trailer the attribution gate checks today.
- The roles a lane runs: the builder, every reviewer, the judge where it ran, and any role a fix round starts.
- A model is named as served only where its route reported it (itd-166); on the host route and wherever a route names no model, it is named as asked.

## Acceptance Criteria

- **Given** a build or drain lane whose builder and two reviewers ran on runner routes, **when** abcd writes the lane's landing commit, **then** the commit names, for each role, the model its receipt reports as served, with the role's name beside it, and no role that ran is left out. *(Proposed; unconfirmed.)*
- **Given** a role kept on the host route, or a route that reported no served model, **when** abcd writes the commit, **then** the role's line names the model asked for and marks it as asked, never as served. *(Proposed; unconfirmed.)*
- **Given** a role that ran below the class it was asked for, under itd-2611150636483483 or itd-2612131636505927, **when** abcd writes the commit, **then** the line names the model that ran and the class asked for, and no surface shows the asked-for class's model as the one that ran. *(Proposed; unconfirmed.)*
- **Given** a branch of several such commits, **when** abcd opens or updates its pull request, **then** the body lists each role with the models that served it across the branch, once each, beside abcd's own label. *(Proposed; unconfirmed.)*
- **Given** a lane whose receipts cannot name a model for a role that ran, **when** abcd would write the commit, **then** it refuses the commit naming the role and the receipt, as a lane with no model to disclose is refused today. *(Proposed; unconfirmed.)*
- **Given** a branch a host session built and landed through `abcd land` with a recorded review receipt, **when** abcd records the receipt and opens the pull request, **then** the receipt keeps the model each reviewer ran on, and the pull request body names the building model, each reviewing model and the abcd version that recorded them. *(Proposed from the person's request of 18 December; unconfirmed.)*
- **Given** the per-role lines, **when** the attribution gate and `abcd lint outbound` read the commit and the pull request body, **then** both accept them, and a line that names a role abcd's role record does not list is refused naming it. *(Proposed; unconfirmed.)*

## What's Out of Scope

- What a team does with the record: itd-2612161516081322 lets a team ignore or flag a pull request by the models that made it.
- Which model meets each class: the person's own setting (dcn-2612161515497836, adr-2612100728170293 point 2), set up through itd-2612161516090811.

## Open Questions

- **The trailer's shape.** One `Assisted-by:` line per role with a role tag, or a separate trailer per role beside a single `Assisted-by:`. Either needs the attribution convention of adr-43 and `scripts/check-attribution.sh`, which accept exactly three forms today, to accept it. On 18 December the person gave a direction: one line naming abcd's version, the model that built and the models that reviewed, either inside `Assisted-by:` or beside it; they named both as acceptable, so the choice between the two stays for the planning interview, weighed against the kernel's own form, which allows tools after the agent and model.
- **Reversal flag, advisory, for the product thinker to confirm.** itd-91 offers a project the option of no AI acknowledgement at all. The 16 December ruling says the model used is recorded on every commit, which would remove that option for the commits abcd composes.

## Typed Links

- builds on itd-166: the asked and served sides of each call are the facts each line copies.
- builds on itd-2611101419006280: the classes the person maps, which a commit reports the result of.
- refines itd-91: a project's acknowledgement convention, narrowed so that the commits abcd composes always name each role's model; see the reversal flag above.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
