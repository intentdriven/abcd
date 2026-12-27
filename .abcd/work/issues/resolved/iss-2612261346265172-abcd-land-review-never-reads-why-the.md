---
schema_version: 1
id: "iss-2612261346265172"
slug: "abcd-land-review-never-reads-why-the"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "review of land review, 26 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/landreview.go"
remedy: "Count an answer only when the provider reports that the model finished it, and say in the refusal why it stopped and how long it had grown."
resolution: "land review now refuses an answer the provider does not report as finished, whatever it holds, and says why it stopped and how long it had grown; the refused answer is kept and is no return."
impact: fix
---

abcd land review never reads why the provider stopped answering. Where a model runs out of its answer allowance, the refusal says only that there is no Verdict section, so the person cannot tell what went wrong; worse, where the stop comes once the Verdict line is written, what is missing goes unnoticed and the return counts towards a landing. Two review calls on 26 December 2026 spent the whole allowance on reasoning and returned nothing usable.
