---
schema_version: 1
id: "iss-2612162232239900"
slug: "abcd-decide-reviewed-can-only-accept-a"
severity: "major"
category: "process"
source: "user-observation"
found_during: "facilitator reviewing held reversals for itd-2612161234177016"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/decide.md"
remedy: "Give the review a second answer, keep: the decision is stamped reviewed with the verdict kept, the reversal is withdrawn and the earlier rule stands. A kept decision that an intent or spec cites becomes owed work on that record: abcd intent ready refuses the intent, and a build refuses to start, until its plan is reconciled (the criterion that leaned on the reversal narrowed or struck, the amending ADR it owed dropped), and the review walk ends naming the earlier rules kept and the readiness command to run. Leaving a decision unanswered stays possible only by cancelling the whole walk. The rework runs as planning does: the readiness refusal names each kept decision and the criteria that cite it; an agent, on auto, drafts the narrowed or struck criterion and drops the owed amending ADR, and the changed criterion goes to the product thinker as a planning question, since criteria are theirs to sign off; once they accept it the intent records the kept decision as reconciled and readiness passes. An accepted reversal goes the other way: its owed amending ADR is drafted, passes the two-reviewer pair, and only then does the criterion that relies on it bind."
deferred_after: v0.19.0
deferral_reason: "Carried past this cut on purpose: the gap bites only when a facilitator wants to keep an earlier rule, and every reversal held so far (the four of the agent roles draft) was accepted, so no plan rests on a reversal someone wanted kept. Until the keep answer is built, a facilitator who disagrees has no answer but to leave the decision held, which is the harm this issue names, so the deferral rests only on no such disagreement having arisen. The keep answer is built after the cut; the deferral lapses at the next release."
---

abcd decide --reviewed can only accept a held decision: a technical facilitator who reads a held reversal and wants the earlier rule kept has no answer to give, so the decision stays held for later and the plan that relied on it goes on assuming the change (seen 16 Dec, reviewing the four reversals of itd-2612161234177016).

## Deferral 2026-12-16

Deferred past v0.19.0: Carried past this cut on purpose: the gap bites only when a facilitator wants to keep an earlier rule, and every reversal held so far (the four of the agent roles draft) was accepted, so no plan rests on a reversal someone wanted kept. Until the keep answer is built, a facilitator who disagrees has no answer but to leave the decision held, which is the harm this issue names, so the deferral rests only on no such disagreement having arisen. The keep answer is built after the cut; the deferral lapses at the next release.
