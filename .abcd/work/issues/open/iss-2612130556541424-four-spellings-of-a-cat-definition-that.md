---
schema_version: 1
id: "iss-2612130556541424"
slug: "four-spellings-of-a-cat-definition-that"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrixstore.go"
remedy: "Drop a backslash-newline pair inside a word rather than writing a blank, in both arms and the word match, and count a name holding $, $'…' or a backtick before () as possibly cat."
---

Four spellings of a cat definition that textDefinesFunction does not read, so a line that redefines cat keeps cat's here-document exception: an ANSI-C quoted name, a name built from a value, and a continuation inside the name or inside the keyword function. Each such line, whose redefined cat writes to the path its here-document names, is allowed on main, while the plain spellings are refused. Found by the routeflag-1210 security review of 5af9596 and the round-39 reviews of 39b3338; the ruling that landed round 39 folds the round-39 notes into the first follow-up after this release.
