---
schema_version: 1
id: "iss-2610252214376795"
slug: "01-product-03-mental-model-md-85-says"
severity: "minor"
category: "drift"
source: "agent-finding"
found_during: "brief single-source study, 2026-10-25, reader S05"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/01-product/03-mental-model.md"
remedy: "Amend the mental-model sentence to say the press release and three surface chapters (01-ahoy, 05-intent, 07-library) carry an ## Acceptance block, and that the rest of surface acceptance lives in the delivering intents' criteria, with the truth rule and the doc-fidelity gate holding each chapter to the code. Do not add 33 blocks."
refines: [iss-2609091956001547]
---

01-product/03-mental-model.md:85 says 'The brief's press release and surface chapters carry an ## Acceptance block'. Neither 34-build.md nor 38-land.md carries one, and only 3 of the 36 chapters under 04-surfaces/ do.

Carried over from iss-2610262030567363 when it was closed as a duplicate: 19-identity.md has no ## Acceptance section; its sections run from Sub-verbs to References, and its only statement of acceptance is a sentence naming iss-143 as its acceptance corpus (line 124 when filed, now 154). At 6f268a0 only 01-ahoy.md, 05-intent.md and 07-library.md under 04-surfaces/ carry the block. The duplicate words the amended sentence as the press release and some surface chapters carrying the block and the rest resting on the truth rule and the doc-fidelity gate; that sits beside this record's wording rather than against it, so the amended sentence names both. The consistency pass of 2026-10-26 filed it as finding 63 (cfk-377b88c76bffa00f).
