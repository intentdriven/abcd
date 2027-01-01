---
schema_version: 1
id: "iss-2701011922269795"
slug: "the-landing-page-draft-gives-the-section"
severity: "minor"
category: "documentation"
source: "plan-review"
found_during: "review of the draft for landing-page material, 1 January 2027"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-2701011529397548-a-project-keeps-the-material-for-its.md"
remedy: "Allow after the # only what a heading anchor is made of (letters of any script, digits, hyphens and underscores, to a stated length), have lint refuse anything else by field, and go on leaving unchecked whether the heading exists."
---

The landing-page draft gives the section part of a footer entry no shape

In itd-2701011529397548 a footer entry may be a Markdown file followed by `#` and a section. The path bound and the existence check end at the `#`, and what follows is not among the values the free-text rule names, so the drafted lint would take any characters there, although a website is expected to build an address from them. Planning has to decide what a section name may hold and whether lint refuses the rest.
