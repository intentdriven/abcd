---
schema_version: 1
id: "iss-2611040337050157"
slug: "abcd-docs-fidelity-apply-is-not"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "the v0.17.0 cut and the overnight lanes, 2026-11-04"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/docfidelity"
remedy: "Skip a sentence whose replacement already stands on that line and a flag already recorded for that commit and sentence; a test applies twice and asserts one result."
resolution: "Apply now reads an edit as applied when the chapter carries its replacement with no instance of the sentence outside it, skips a flag the ledger already holds for the same chapter, sentence and commit, and writes nothing when nothing is left; TestApplyTwiceAppliesOnce applies twice and asserts one replacement and one flag."
impact: fix
---

abcd docs fidelity --apply is not idempotent: run twice on 2026-11-04, a replacement that begins with the sentence it replaces is matched and applied again, doubling the clause in the brief and duplicating its flag.
