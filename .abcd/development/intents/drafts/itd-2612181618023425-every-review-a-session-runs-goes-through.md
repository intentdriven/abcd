---
id: itd-2612181618023425
slug: every-review-a-session-runs-goes-through
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612181618048060]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# abcd writes every reviewer's brief

## Press Release

> Every review a session runs goes through abcd, and abcd writes the reviewer's brief. Whether a change is built by abcd's loop or by hand, the reviewers who judge it before it lands are briefed by abcd: the whole change from its base to its head, judged against its intent or spec first, and the earlier findings only afterwards, as a check that each one closed. The landing gate refuses a review that names no brief abcd wrote for that head, so a session's checklist of the fixes it made no longer stands in for abcd's brief by accident; where abcd sends the brief itself, in its build loop on a runner route and its provider reviewer, nothing the session writes reaches the reviewer at all.

## Why This Matters

> abcd's build loop already hands the whole lane head to fresh validators after every fix round, and the landing gate refuses a delta review of code (dcn-2611042205556221). But a session that reviews a branch by hand writes the reviewers' prompt itself, and `abcd land --review-brief` prints only the return's format. On 18 December a session briefed a re-review as a checklist of the eight fixes it had made, which anchors each reviewer on the fixes one at a time; the gate could see that a full pair read the head, not what the pair was asked to look at. The person's ruling of the same day, that sessions use abcd wherever it exists, makes the hand-written brief a workaround abcd should close.

## Mechanism

> We expect a brief abcd writes to catch more of what a change gets wrong as a whole because it puts the change and its intent before the earlier findings, and because the session that made the fixes no longer chooses what its judges look at; research on self-repair finds a model's feedback on its own work is the bottleneck (https://arxiv.org/abs/2306.09896). This would be shown wrong if, over the next twenty branches reviewed through the abcd-written brief after a fix round, the reviewers found no more cross-fix or whole-change defects than the twenty reviewed before it, or if, on a route where abcd sends the brief itself, a reviewer could be given anything else.

## Scope Conditions

- Every review pair recorded through `abcd land --record-review`, whoever runs the reviewers: the build loop, a drain, a host session or a person.
- The reviewer agents abcd ships (the ruthless and the security reviewer) and the one-shot provider reviewer `abcd land review <provider>`, which is being built on its own branch (gemrev-1218) and lands before this intent is built; if it has not landed by then, the criterion naming it is held, not invented.
- abcd writes and checks the brief; it still starts no agent itself on the host route, which stays host-delegated.
- The binding has a limit on the host route: there the session still dispatches its reviewers and relays the return, so a digest shows only that the session obtained abcd's brief, not that the reviewer was given it alone. It closes the accident, a hand-written brief; the binding is whole only where abcd sends the brief itself: the build loop on a runner route (a drive or a walled runner) and the provider reviewer. A loop stage handed to the host's own agent is classed with the host route.

## Acceptance Criteria

- **Given** a branch and its intent or spec, **when** `abcd land --review-brief` runs, **then** it prints the whole reviewer prompt: the base and head, the intent or spec to judge against, the order (the whole change first, then each earlier finding as a check that it closed) and the return format. The intent or spec is read as the base commit holds it, never as the branch under review rewrites it; one the branch itself adds is not taken as the yardstick but named in the brief as part of the change under review, and the earlier findings are quoted as fenced data with a size bound, never as instructions. *(Proposed.)*
- **Given** a branch with no intent or spec (an issue fix, or a records branch that adds its own drafts), **when** the brief is printed, **then** it judges the change against the issues its `Resolves:` and `Refs:` trailers name, as the base holds them, or against the change and its commit messages alone where it names none, and says which. *(Proposed.)*
- **Given** a delta review resting on an earlier full pair (`--rests-on`, records and docs only, dcn-2611042205556221), **when** the brief is printed, **then** it asks for the follow-up alone, as the delta rule means, not the whole change. *(Proposed.)*
- **Given** a branch that has had a fix round, **when** the brief is printed, **then** it lists the earlier findings after the whole-change task, never before it and never as the task itself. *(Proposed.)*
- **Given** a review return, **when** `abcd land --record-review` records the pair, **then** the receipt keeps the digest of the brief each return answered, and a return that names no abcd-written brief for that head is refused, naming the command that prints one. *(Proposed.)*
- **Given** the build loop's validator briefs, **when** a lane's validate stage writes them, **then** they are composed by the same brief composer and registered for that head, so the loop's own review record (`recordOwnReview`, through the same record function) passes the new gate rather than being refused or going around it. *(Proposed.)*
- **Given** the ruthless and security reviewer definitions abcd ships, **when** one is dispatched without abcd's brief, **then** its own instructions carry the same order. *(Proposed.)*
- **Given** the provider reviewer `abcd land review <provider>` once it has landed, **when** it sends its material, **then** the instruction is the same brief, and the receipt records that abcd sent it. *(Proposed.)*

## Open Questions

_None recorded yet._

## Decisions

- Takes up the private ideate verdict of 18 December on reviewing fixes in the round (reframed): abcd owns the brief rather than trying to enforce how a reviewer reads, and the final pass judges the whole change first and the earlier findings second. A reviewer attestation was rejected as ceremony.
- The person asked on 18 December for this intent to be planned unattended and built as a priority on Wednesday 23 December.
- Minor wording the third whole-change review left is captured as iss-2612181644066149, for the planner to settle in this text before planning, by the person's rule that minor findings are captured after round three.

## Typed Links

- builds on itd-2612181618048060: a hand-written brief is the workaround that intent turns into a recorded test.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the person expects reviewers briefed by abcd, whole change first, to find more whole-change defects after a fix round than reviewers briefed by the session that made the fixes, shown wrong if twenty branches reviewed through the abcd brief find no more than the twenty before it
