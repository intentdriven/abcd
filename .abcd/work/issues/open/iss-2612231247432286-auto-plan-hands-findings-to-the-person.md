---
schema_version: 1
id: "iss-2612231247432286"
slug: "auto-plan-hands-findings-to-the-person"
severity: "major"
category: "process"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/autoplan.go"
remedy: "Read facilitator.mode in planReviewStage. Under auto, hand a FIX FIRST plan back to the technical facilitator instead of the person, say so in the hand-back, and give its findings and the steps: queue with abcd mode queue --act <class> only a finding that an act reserved to the person would answer, settle every other finding with abcd decide, edit the draft, and run build --auto-plan again. A finding that changes the acceptance criteria is settled the same way: the changed draft passes adr-2610310235000654's four-part substitute again, its two fresh reviews of the new bytes included, which stands in for the person's sign-off on those criteria. Off auto, keep the person's planning interview. Record the auto amendment to adr-2610310235000654 as a decision; update commands/build.md, and the line in commands/intent.md that makes acceptance-criteria authoring human-only, to match; and test both modes."
deferred_after: v0.19.2
deferral_reason: "Put off for v0.19.3 under dcn-2612271228313835. A plan review that fails under auto still sends the draft to the person; until the fix, a session can settle the findings with abcd decide and run the auto plan again."
---

build --auto-plan hands its review findings back to the person even when the technical facilitator is on auto. A FIX FIRST verdict from either plan review hands the lane back as not-planned, and commands/build.md tells the session to point the person to the planning interview, whatever the facilitator mode. In the code, planReviewStage (internal/core/implement/loop/autoplan.go) reads no facilitator mode: where a review did not pass it returns one fixed reason, which sends the draft to the person's planning interview. On 23 December 2026 sessions on the other account kept asking the person to plan, and the person asked why; the coordinating session settled the findings with abcd decide and ran --auto-plan again. One such hand-back is run-2612231205331895, which returned itd-2612161413391767 at 12:34Z that day in a repository set to auto. Cost: days of delay on one intent (estimate) and the person's attention. It is major because an intent waited days and the person was asked for what the facilitator could settle. The rule for an absent person says that an intent's open planning question is never a reason to stop (awayBlock in internal/surface/cli/hook_away.go). Under auto the facilitator settles planning questions with abcd decide, and dcn-2612111730178396 already gave agents on auto the drain's hand-backs, the same kind of judgement. The four-part substitute of adr-2610310235000654, its two passing plan reviews included, stays the bar for planning without a person; what changes under auto is only who answers the findings. That adr's own text sends every finding to the person, and one alternative it rejects gives as its reason that rewriting the draft is the person's judgement, so the fix needs that part amended for auto by a recorded decision, not only a new reason string. Any project that plans with the facilitator on auto has the same.

## Deferral 2026-12-27

Deferred past v0.19.2: Put off for v0.19.3 under dcn-2612271228313835. A plan review that fails under auto still sends the draft to the person; until the fix, a session can settle the findings with abcd decide and run the auto plan again.
