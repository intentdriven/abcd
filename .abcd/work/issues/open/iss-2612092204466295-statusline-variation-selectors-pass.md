---
schema_version: 1
id: "iss-2612092204466295"
slug: "statusline-variation-selectors-pass"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "Fable review of status-line lane ce61d0c (run-2612090641027245), 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/05-internals/03-configuration.md"
remedy: "Either word the bullet as the check stands or have checkTableText refuse a variation selector outside the declared figures (the sanitiser gap is iss-2610140720357027)."
---

The brief's status-line text-refusal bullet says a zero-width rune is refused alone and that the joiner and variation selector inside the bundled figures pass, but checkTableText refuses only what termsafe.IsHidden lists, which holds neither U+FE00-FE0F nor U+E0100-E01EF, so a repository's word slot can carry up to 37 invisible variation selectors to the person's terminal and the board; the joiner half describes nothing, since no declared figure holds U+200D.
