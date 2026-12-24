---
schema_version: 1
id: "iss-2612231255505218"
slug: "decide-holds-the-person-s-own-ruling"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "recording the decisions of 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/decide_gap.go"
remedy: "Let decide record a ruling as the person's, stored and shown as a claim that is not yet confirmed. Keep the hold on every one-way decision recorded on auto, a claimed ruling and anything an agent decided itself alike, so that no agent can clear a hold by naming the person: only abcd decide --reviewed lifts it, which already refuses an agent session and asks for the typed id at a terminal. The record, its listing and abcd shown by id say whose ruling it is recorded as and that it waits only for the person's confirmation; a test records a claimed ruling in an agent session and finds it held and the review refused."
---

With the technical facilitator on auto, abcd decide has no way to say that the person made a ruling, so a one-way ruling of the person's own is marked on_auto and held for the facilitator, as if an agent had taken it, and a later session reads that it may not act on what the person has already allowed. Seen on 23 December 2026 with dcn-2612231246194442. The code holds every one-way decision recorded while the mode resolves to auto, whoever ruled (decideMeta in internal/surface/cli/decide_gap.go). The record's text can say whose ruling it was, but its fields cannot, so the hold reads the same either way. The hold is answered by the person's own review, abcd decide --reviewed, which is right and stays. Related: iss-2612162212260030 (how that review asks for proof of the person). Any project that records decisions with the facilitator on auto has the same.
