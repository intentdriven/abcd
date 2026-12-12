---
schema_version: 1
id: "iss-2612092204420242"
slug: "statusline-refusal-sentence-garbled"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "Fable review of status-line lane ce61d0c (run-2612090641027245), 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/05-internals/03-configuration.md"
remedy: "Restore the pronoun: that carries ... or runs past 40 runes is refused alone."
---

The brief's text-refusal bullet for the status-line table no longer parses: a fix round removed its relative pronoun, leaving a subject with two finite verbs (carries ... or runs past 40 runes, is refused alone).
