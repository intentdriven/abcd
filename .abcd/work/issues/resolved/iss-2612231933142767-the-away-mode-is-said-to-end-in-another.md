---
schema_version: 1
id: "iss-2612231933142767"
slug: "the-away-mode-is-said-to-end-in-another"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "the review pair on hostopen-1223"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules/inject.go"
remedy: "Keep the mark by the root commit of the repository whose block it is, and let a prompt read, set and drop only the mark of the repository it stands in."
resolution: "The mark is kept by repository. A prompt reads, sets and drops only the mark of the repository it stands in and carries the others along, so a session is told of an end only where the mode ended, once, and a second repository's own away mode leaves the first one's mark alone. The lines a session reads of an end, and of a record that cannot be read, say that they speak of this repository."
impact: fix
---

A session that moves to another repository is told there that the away mode has ended while it still holds at home. The mark that a session was sent the away block is kept by session alone, and the prompt hook gives the ended line where the repository it stands in has no away record. So a session given the block in one repository, whose next prompt comes while it stands in a second one abcd manages, reads that the checks no longer hold, and its mark is dropped. The checks at a question and at a turn's end read the record of the repository the session stands in, so at home they still refuse, and the next prompt there sends the block whole. Read in the code by both reviewers, not run.
