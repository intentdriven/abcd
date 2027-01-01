---
schema_version: 1
id: "iss-2612312000509369"
slug: "drain-judge-receipts-are-numbered-two"
severity: "nitpick"
category: "inconsistency"
source: "agent-finding"
found_during: "small checks after the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/drain.go"
remedy: "Count from 1 in judgeSpent, with a test that reads an older drain state with a spend on its first receipt and requires the refusal to name receipt 1."
---

Two refusals about the judge fallback receipts of a drain number them differently.

In internal/core/implement/loop/drain.go, judgeSpent calls the first judge fallback receipt receipt 0, and judgePlaced calls it receipt 1, as the other refusals of the drain state count from 1. No count, limit or stored value comes out wrong: the number appears only in the refusal a person reads over a drain.json that abcd did not write as it stands.
