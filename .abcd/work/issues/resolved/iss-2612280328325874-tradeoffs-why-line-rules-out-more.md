---
schema_version: 1
id: "iss-2612280328325874"
slug: "tradeoffs-why-line-rules-out-more"
severity: "nitpick"
category: "documentation"
source: "user-observation"
found_during: "review of v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/03-evidence/04-tradeoffs.md"
remedy: "Make the Why line rule out the same shapes as the Chose line."
resolution: "The Why line now rules out the same shapes as the Chose line."
impact: internal
---

The tradeoffs chapter's entry on bare commands rules a show or stats with no operand out in its Chose line, and its Why line rules show, stats, list and view out of the namespace altogether.
