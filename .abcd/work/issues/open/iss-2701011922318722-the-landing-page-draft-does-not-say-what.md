---
schema_version: 1
id: "iss-2701011922318722"
slug: "the-landing-page-draft-does-not-say-what"
severity: "minor"
category: "documentation"
source: "plan-review"
found_during: "review of the draft for landing-page material, 1 January 2027"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-2701011529397548-a-project-keeps-the-material-for-its.md"
remedy: "Have lint report a repeated, unclosed, nested or overlapping section marker and a repeated settings key as errors that name the place, and have the form say that no reader takes a value from a section or field so reported."
---

The landing-page draft does not say what a section marked twice or a field given twice means

itd-2701011529397548 marks each README section with a pair of comments and has no rule for a name marked twice, a marker left open or two sections that overlap, nor for a key written twice in the settings file. Two readers could then take different text from one repository, so that abcd checks one value and a website shows another. Planning has to decide what each case means.
