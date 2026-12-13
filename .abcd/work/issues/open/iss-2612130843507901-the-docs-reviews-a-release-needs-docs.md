---
schema_version: 1
id: "iss-2612130843507901"
slug: "the-docs-reviews-a-release-needs-docs"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "v0.19.0 release cut retrospective"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/launch.md"
remedy: "Run the docs-currency review and the brief-surface cross-check against the default branch ahead of the cut, on a schedule or after merges that touch the brief, commands or docs, filing what they find, so cut day reviews only the delta since the last clean run"
---

The docs reviews a release needs (docs fidelity, the docs-currency review and the brief-surface cross-check) run only on cut day, so the drift since the last cut is found and fixed inside the cut: the v0.19.0 cut found 30 stale statements and needed two fix rounds and two delta reviews, about 90 minutes, before the roll could be made.
