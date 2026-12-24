---
schema_version: 1
id: "iss-2612230849180923"
slug: "a-change-that-made-the-guard-refuse"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/hostheld_test.go"
remedy: "Assert the exact set of corpus lines that are held, so that a new hold has to be looked at and accepted. Test: make hostHeldShapeOf report a shape for every line beginning `abcd ` and the corpus test fails."
---

A change that made the guard refuse everyday commands in unattended sessions could pass abcd's tests. TestHostHeldRepoCorpus reads the mined corpus of everyday commands through hostHeldShapeOf and only logs the lines that would be held. It fails only when the longest line passes the size cap or the corpus is empty. Its comment says it only reports, so the gap is in what it compares, not a broken assertion. The hand-written plain lists, in the core package and in the hook tests of internal/surface/cli, are the other checks against false holds, and they do not cover the corpus: for example, no row there begins `abcd `, though corpus lines do. This is a gap in the tests, found by reading. No everyday command was seen to be wrongly refused; only the check is missing.
