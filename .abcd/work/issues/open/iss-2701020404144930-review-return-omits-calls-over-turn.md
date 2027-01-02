---
schema_version: 1
id: "iss-2701020404144930"
slug: "review-return-omits-calls-over-turn"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/vertexai/converse.go"
remedy: "Have the conversation report the calls it did not serve and show their number in the return; test first a turn of 33 calls."
---

Tool calls refused for being over the limit of one turn appear nowhere in the return of a review. Where one turn of the model makes more than 32 calls, the later ones get an error in place of an answer (internal/adapter/vertexai/converse.go) and never reach the review, so neither the Tool calls: line nor Tool answers cut at a bound: counts them. A reader of the return cannot tell that the model was refused part of what it asked to read. Read in the code, not run.
