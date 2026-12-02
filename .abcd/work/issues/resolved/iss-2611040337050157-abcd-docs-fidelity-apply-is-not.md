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
resolution: "Apply and the gate now read an edit as applied by one rule: the chapter carries its replacement and no instance of the sentence stands outside it. Apply passes such an edit over, records a flag for every edit it writes, keyed on chapter, sentence, replacement and commit, and writes nothing when nothing is left; the gate lets an applied, flagged edit proceed, a replacement that begins with its sentence included. TestApplyTwiceAppliesOnce, TestApplyFlagsEveryEditItWrites, TestTheGateReadsAnAppliedPrefixReplacementAsApplied and TestApplyRefusesASentenceStandingOutsideItsReplacement cover it."
impact: fix
---

abcd docs fidelity --apply is not idempotent: run twice on 2026-11-04, a replacement that begins with the sentence it replaces is matched and applied again, doubling the clause in the brief and duplicating its flag.
