---
schema_version: 1
id: "iss-2612092055074534"
slug: "harness-name-rule-fold-cases"
severity: "minor"
category: "documentation"
source: "plan-review"
found_during: "security review of the harness-age plan at 1ac84a7"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/specs/open/spc-2610031342374947-when-a-person-runs-abcd-s-check-on.md"
remedy: "State each refused case for both fold settings in the spec's TestHomebrewNamesThePackageFromThePath, and name the order as: every byte ASCII, then ASCII lower-casing under fold, then the name rule; reword dcn-2612092011283513 the same way."
---

The planned harness update-step classifier (spc-2610031342374947, open on branch harnessage-1209 until it lands) states its refused ASCII name cases without saying fold on or fold off, apart from the Kelvin-sign and Cyrillic cases, and the phrase the ASCII test can be read as the whole name rule, which would make the Claude-Code case-variant test unpassable. A table test with the fold field at its zero value would cover the space, semicolon, backtick, dollar, ESC and leading-dash cases with fold off only, while darwin runs fold on.
