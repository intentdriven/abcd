---
id: itd-2612141509467149
slug: a-person-runs-a-simple-model-comparison
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# A person runs a simple model-comparison experiment from one

## Press Release

> A person runs a simple model-comparison experiment from one CLI command. abcd asks which models to use for building and which for reviewing, offering every route it can reach (a local model server, an OpenAI-compatible API, a subscription host) and probing each pick answers; it then plans, takes one approval, launches every copy, records the machine's load throughout (memory, swap, CPU, GPU, the local server's memory, overlapping test runs), and ends with a short summary of findings per model: pass rate, review verdicts, minutes per copy and peak load. No hand scripts, no run id copied between commands, no pinned-binary mismatch. Assumption to test: a small experiment (two tasks, three models, three copies each) takes about 2 to 4 hours unattended on one machine, local models running one at a time, and about 10 minutes of the person's time (choosing models and approving). Grounds: the 14 Dec local-model matrix took three failed tries, two hand-written scripts and a copied run id before it launched (see the handover's WEDNESDAY-MATRIX.md list).

## Why This Matters

> _Why this matters to the user — replace before planning._

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

> _Required (the itd-1 discipline): add at least one Given-When-Then bullet describing the verifiable bar for "shipped" before this draft can be planned._

## Open Questions

_None recorded yet._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
