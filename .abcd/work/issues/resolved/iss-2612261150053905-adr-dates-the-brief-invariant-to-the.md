---
schema_version: 1
id: "iss-2612261150053905"
slug: "adr-dates-the-brief-invariant-to-the"
severity: "nitpick"
category: "documentation"
source: "agent-finding"
found_during: "settling what the reviews of the drop tips change left"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/decisions/adrs/2612241302351648-a-model-that-has-read-an-outsider-s-text.md"
remedy: "Say in the record's consequences which step writes the invariant, and that the brief does not hold it yet"
resolution: "The consequences name the spec's second step as the one that writes the rule's own invariant, and say which piece of the rule invariant 22 covers already; the decision is unchanged"
impact: internal
---

adr-2612241302351648 reads as if the brief gained its new invariant when the record was accepted, while spc-2612241812552429 writes it only in its second step
