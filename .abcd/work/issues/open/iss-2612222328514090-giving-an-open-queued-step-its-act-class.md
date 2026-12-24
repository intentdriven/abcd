---
schema_version: 1
id: "iss-2612222328514090"
slug: "giving-an-open-queued-step-its-act-class"
severity: "nitpick"
category: "bug"
source: "review-followup"
found_during: "review of queueact-1220 (PR 2203), rounds 3 and 4"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/verbs.go"
remedy: "Run the same queueBudget check before adding the class, and refuse or shed as AddStepAct does."
---

Giving an open queued step its act class (QueueStepOnceAct, verbs.go about line 310) grows the queue without the budget check AddStepAct makes, so a queue at its bound can pass queueBudget by an act name's bytes. Fit and the file cap absorb it and nothing is lost.
