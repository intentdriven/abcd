---
id: dcn-2612100802436417
slug: the-acknowledgements-md-references-entry
date: 2026-12-10
door: two-way
risk: low
reverse: "Add the references entry in step 4's change instead."
files: ["ACKNOWLEDGEMENTS.md"]
on_auto: true
---
2026-12-10 — The ACKNOWLEDGEMENTS.md references entry for Google's Vertex AI REST reference, which the vertexai package comments cite, is deferred from step 4 to step 6 of spc-2612081304326083, where adr-2612081302311943 is accepted citing the same sources, so the entry and the ADR land together; AGENTS.md asks for the entry in the change that cites a source, so this is a deliberate one-step deferral, owed by step 6 (the step-4 plan's open question 9).

2026-12-10 — Withdrawn in step 4's review fix round, and not deleted silently: the deferral was not this run's to take, because AGENTS.md asks for the acknowledgements entry in the same change that integrates a tool or cites a source, never later, and a builder's own decision cannot waive that rule. The fix-round commit on top of a9e833fd96 adds the references entry for Google's Vertex AI REST reference (generateContent and streamGenerateContent) to ACKNOWLEDGEMENTS.md in step 4's change; step 6 extends it when adr-2612081302311943 is accepted, and owes nothing in its place.
