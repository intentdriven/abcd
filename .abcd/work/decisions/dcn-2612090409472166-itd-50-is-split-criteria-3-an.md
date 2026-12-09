---
id: dcn-2612090409472166
slug: itd-50-is-split-criteria-3-an
date: 2026-12-09
door: two-way
risk: low
reverse: "Move criteria 3 and 4 back into itd-50 and its spec, plan them there, and retire the new draft intent"
on_auto: true
---
2026-12-09 — itd-50 is split: criteria 3 (an unachievable hand-back moves the intent to drafts with replan_reason and its audit notes, and the run's summary lists it for a replan) and 4 (a hand verification offered to the product thinker once every machine-checkable criterion reads met, recorded as a grounds entry, a rejection reopening the intent) leave itd-50 for a new draft intent, and itd-50 delivers criteria 1, 2 and 5, its spec spc-2609211924346308 closing when lane-1 of run run-2612090107083784 lands. Grounds: the intent auditor judged both criteria not met in two consecutive rounds of this lane (rounds 1 and 2, the second against c392985d2), and neither can be built inside a build lane. Criterion 3 needs a records-only landing for a handed-back lane, because the landing carries records to the default branch only on a validated lane's branch, a handed-back lane never lands, and the loop never writes the checkout a run started from; no record plans that landing. Criterion 4 needs the loop to wait on the person's answer at the landing, and every wait the loop hands out today is for an agent. The person is away, so the technical facilitator rules on the scope instead of asking, and a further fix round would only spend the cap on work the lane cannot reach. To reverse: move criteria 3 and 4 back into itd-50's acceptance criteria and its spec's criterion map, plan them there (the records landing and the person-facing wait first), and close or merge the new draft intent.
