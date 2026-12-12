---
schema_version: 1
id: "iss-2612092204466295"
slug: "statusline-variation-selectors-pass"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "Fable review of status-line lane ce61d0c (run-2612090641027245), 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/05-internals/03-configuration.md"
remedy: "Word the bullet as the check stands, naming iss-2610140720357027 for the variation selectors; the masking itself belongs to that issue, not to a second fix here."
---

The brief's status-line text-refusal bullet says more than checkTableText does: it says the joiner and the variation selector pass only inside the bundled figures, but the check refuses only what termsafe.IsHidden lists, which holds neither range of variation selectors, so the bullet overstates what is refused; and the joiner half describes nothing, since no declared figure holds U+200D. The characters themselves are the open sanitiser gap iss-2610140720357027, whose remedy covers this slot too; this record is the brief's wording only.
