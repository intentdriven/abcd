---
id: itd-2612131636505927
slug: reviews-always-run-on-the-two-strongest
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611101419006280, itd-2610240922461281, itd-2612100728152309]
refines: [itd-2611150636483483]
related_intents: [itd-2612100707088457, itd-2612230820598786]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# Reviews stay a step above the build when the strongest model runs out

## Press Release

> A person who sets their reviews to the two strongest model classes, research and top (Fable and Opus in today's class map), has the strongest review always made a step above the build. When the strongest class runs out of budget part-way through a run, abcd does not quietly review with a smaller model. It tells the person in one line that the strongest class is out, and offers to lower the builder by one class, from top to default (Sonnet today), so the review that can still run, at top, stays a step above the build. The person takes the offer or leaves it; abcd never takes it for them. Every record names the class and model each role ran on, so a lowered builder is never read as the stronger model's work, and the builder goes back to its own class when the strongest class has budget again.

## Why This Matters

> On 2026-12-13 the person ruled that reviews stay on the two strongest classes and that, when the strongest runs out, the builder is lowered by offer rather than the reviewers (dcn-2612131637299397). A review made by a model no stronger than the builder tends to miss what the builder missed, and long unattended runs have stalled when the strongest class ran out (`.abcd/development/research/notes/autonomous-run-2026-11-14.md`, event 10). Today nothing ties the review set to the builder's class: the bundled set is one reviewer at research, abcd's own repository is ruled to name top (dcn-2612230812482298), and the implementer is launched with no class at all, so there is nothing to lower and nothing to compare. The fallback draft itd-2611150636483483 lowers a role that has run out; this intent is the other half, keeping review above the build by lowering the builder instead. *(Note, 2026-12-25: this repository is to name `research` alone, not `top` (dcn-2612251011320627).)*

## Mechanism

> We expect the offer to keep a run moving without weakening review because the builder's class, not the reviewers', is the one a run can give up: the top class still has budget when the research class is out on a plan that counts classes apart, so the review at top goes on, and a builder at default keeps it a step below. This would be shown wrong if the provider counts every class against one shared budget, so that top runs out with research (the scope conditions of itd-2611101419006280 say a subscription's classes share one usage window), or if work built at default is sent back in review so often that the offer saves less waiting than it costs, which the per-reviewer record of itd-2610240922461281 can count once each record names the builder's class.

## Scope Conditions

- The classes and their order are those of `models.classes` (itd-2611101419006280); the rule speaks of classes, and the models behind them are the person's map.
- The offer needs the builder to be launched at a class. The implementer is launched with no class today; giving it one is step 2 of itd-2612100728152309, which this intent depends on and does not duplicate.
- The refusal of a review by the model that wrote the change is fixed and applies in every repository today; it becomes a repository setting only once itd-2612100550191217 ships (dcn-2612100550191154). Under it a reviewer whose model wrote the change is moved to another class, so with the builder at top the top seat today goes to default (dcn-2612100540285995). What the top seat does then is open question 6; until it is settled, the rule this intent guarantees is that the research review runs above a builder at top, and that no review is moved below the builder's class by this intent.
- The offer is made only where a person can answer it, and is never taken for them; with no answer the run waits as it does today. How it reaches a person who is away is open question 3.
- The review set and the offer's setting are read from the person's own machine layer, as the class map is. Whether a repository may still lower the review classes, as point 3 of adr-2612100728170293 allows on a spending route, is open question 5.
- The offer helps only where the top class still has budget when the research class does not. That is observed, never assumed from the plan's type: on 10 December research was out of credit while top went on building and reviewing (dcn-2612100540285995), though itd-2611101419006280 expects a subscription's classes to share one window. Where top is found refused together with research, the run waits as it does today and makes no offer.
- The rule acts on reviews abcd launches at a class through a runner; a review a host session runs is only asked for a class.

## Acceptance Criteria

- **Given** a run on a machine whose review set is the research and top classes and a lane built at default, **when** the lane's work is reviewed, **then** one review runs at research and one at top, and the record names each reviewer's class and model.
- **Given** a lane built at top, under the refusal of a review by the model that wrote the change, **when** the lane's work is reviewed, **then** the research review runs, and the top seat is handled as open question 6 decides, the record saying which.
- **Given** a run whose research class is found exhausted, **when** a lane's builder is next due, **then** the run says in one line that research is out and offers to lower the builder from top to default, and nothing changes until the person answers.
- **Given** the person takes the offer, **when** the builder next runs, **then** it runs at default, the review at top goes on, and the run's record, the receipt and the commit trailer each name the class asked for and the model that ran.
- **Given** the person leaves the offer, or nobody answers it, **when** the builder is due, **then** the builder stays at its class and the run waits for research as it does today, saying so in one line.
- **Given** research found exhausted and top found refused in the same window, **when** the builder is next due, **then** no offer is made and the run waits as it does today, saying why in one line.
- **Given** research exhausted, **when** a review is due, **then** no review runs below top: the review is never moved to default or small.
- **Given** a builder lowered by the offer and research available again, **when** the builder is next due, **then** it runs at its own class, and the record says the lowering has ended.

## Open Questions

1. **What a review round counts while research is out.** The review at top alone may complete the round, with the record saying research was out; or the research review stays owed and the round waits for it. The first keeps work moving; the second keeps the two-class rule whole.
2. **Whether the bundled review set changes.** The bundled set is one reviewer at research, and abcd's own repository is ruled to name top (dcn-2612230812482298). The ruling is the person's for their runs; whether it becomes the bundled default, and what abcd's own `.abcd/config.json` names, is open. Answered on 23 December 2026 for both (dcn-2612230812482298, dcn-2612230825310173): the bundled reviewers are to be one per role at the class this intent calls top, to be named strong, and abcd's own `review.reviewers` key is deleted in the same last step of itd-2612230820598786. *(Note, 2026-12-25: the one part of that answer to change for this repository is its class. On the deletion of the key in step 4, dcn-2612251011320627 takes no side.)*
3. **How the offer is put when nobody is at the terminal.** A queued step under away mode, a standing answer the person sets ahead of time, or neither.
4. **How a reviewer the person routes to a model outside the class map** (itd-2612100707088457) meets the rule.
5. **Whether a repository may lower the review classes below the two strongest** for a person who set this rule. Point 3 of adr-2612100728170293 lets a repository's `review.reviewers` lower a class on a spending route; keeping the two-class rule whole would amend that point, and leaving it lets a repository weaken a review the person asked for.
   On 2026-12-23 the person ruled this repository's review set to be `top` alone (dcn-2612230812482298); the general question stays open. *(Note, 2026-12-25: this repository's review set is to be `research` alone (dcn-2612251011320627).)*
6. **What the top seat does when the builder is at top.** It may go to default as today while research runs (the review set then holds a review below the build; never while research is out, when no review runs below top), wait for another top-class model, or the builder's own class may be default whenever research is available, so the top review never meets its own work. A set of one reviewer at top, as the bundled set is to be (itd-2612230820598786), asks the same question with two answers, `everyday` and `hardest` in the new words, and one answer here settles both. Either way abcd adds no `xhigh` there: the security review takes that class's own effort unless the person's `review.effort` names one.
   - **To `everyday`, today's rule.** Gain: no new rule, less spent, and the strongest class is left for other work. Cost: the reviewer is a step below the model that wrote the lane, and a reviewer no stronger than the builder tends to miss what the builder missed (dcn-2612131637299397).
   - **To `hardest`.** Gain: the review stays a step above the build. Cost: it spends the strongest model, which runs out first, and the suggested model there is a Fable one, which no work uses (dcn-2612230812482298), so the person would map another.

## Typed Links

- refines: itd-2611150636483483 (fallback to a smaller model when a budget is exhausted): this intent settles that no review role falls back, and lowers the builder by offer instead (dcn-2612131637299397).
- builds_on: itd-2611101419006280 (the class map and its order), itd-2610240922461281 (how many models review) and itd-2612100728152309 (a class per role, the implementer included).
- related: itd-2612100707088457 (reviewers on a harness-less model).
- related: itd-2612230820598786 (a suggested model and effort for each class and review), which moves the bundled reviewers to the class this intent calls top and renames the classes.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
