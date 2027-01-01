---
schema_version: 1
id: "iss-2701011922294425"
slug: "the-landing-page-draft-does-not-refuse"
severity: "minor"
category: "documentation"
source: "plan-review"
found_during: "review of the draft for landing-page material, 1 January 2027"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-2701011529397548-a-project-keeps-the-material-for-its.md"
remedy: "Refuse the runes IsHidden names, with line breaks and control characters, in every plain-text setting, refuse them in every marked README section too, and give a criterion that tests one setting and one install line."
---

The landing-page draft does not refuse invisible or direction-changing characters

itd-2701011529397548 refuses line breaks and control characters in the plain-text settings. It does not mention bidirectional controls or zero-width characters, although `IsHidden` (package `internal/termsafe`) already names that set for other parsers, and it sets no character rule for the README sections, among them the install commands a visitor is expected to copy. Planning has to decide which characters each of these may hold.
