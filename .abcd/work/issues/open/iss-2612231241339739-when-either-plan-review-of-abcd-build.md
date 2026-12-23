---
schema_version: 1
id: "iss-2612231241339739"
slug: "when-either-plan-review-of-abcd-build"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "build --auto-plan run-2612231205331895"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/autoplan.go"
remedy: "Read facilitator.mode in planReviewStage: under auto, address the hand-back to the technical facilitator with its findings and the steps: queue with abcd mode queue --act <class> only a finding that an act reserved to the person would answer, settle every other finding with abcd decide, edit the draft, and re-run build --auto-plan; a finding that changes the acceptance criteria is settled the same way, and the changed draft passes adr-2610310235000654's four-part substitute again on the re-run, its two fresh reviews of the new bytes included, which stands in for the person's sign-off on those criteria; off auto, keep the person's planning interview; record the auto amendment to adr-2610310235000654 as a decision, update commands/build.md, and the line in commands/intent.md that makes acceptance-criteria authoring human-only, to match, and test both modes."
---

When either plan review of abcd build --auto-plan does not pass, the run hands the intent back as not-planned with a reason that sends the draft to the person's planning interview, whatever the facilitator mode: planReviewStage fixes that reason (internal/core/implement/loop/autoplan.go:587), and commands/build.md tells the host to point the person there. Under facilitator.mode auto that routing is wrong. There the technical facilitator settles planning questions with abcd decide and re-runs, the away block says an intent's open planning question is never a reason to stop, and dcn-2612111730178396 already gave agents on auto the drain's hand-backs, the same kind of judgement. Run run-2612231205331895 handed itd-2612161413391767 back this way on 23 Dec 2026 at 12:34Z in a repository set to auto, and because the reason named the person, later sessions kept asking the person to plan a draft the facilitator could have settled. adr-2610310235000654's four-part substitute, the two passing plan reviews included, stays the bar for planning without a person; what changes under auto is only who answers the findings. The adr's own text still sends every finding to the person, and its rejected alternative reasons that rewriting the draft is the person's judgement, so the fix needs that part amended for auto as a recorded decision, not only a new reason string.
