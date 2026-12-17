---
schema_version: 1
id: "iss-2612170030400792"
slug: "anyone-who-can-edit-an-intent-or-spec-an"
severity: "minor"
category: "security"
source: "impl-review"
found_during: "keepanswer-1217 Sonnet review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/intent"
remedy: "Tie the (kept) marker to a recorded rework act (the spec or intent's commit after the keep, or a decision naming it) rather than plain text, and read frontmatter citations; until then the docs say the marker is an honour-system reconciliation."
---

Anyone who can edit an intent or spec, an agent included, can clear the kept-decision readiness row by writing (kept) after the citation without reworking the plan, and a citation made only in frontmatter, or by title without the id, is not read at all.

abcd added the kept-decision row, so the gap would not exist without abcd and abcd fixes it (principle abcd-fixes-what-it-adds); no trust boundary is crossed, since the same editor can already clear the row by deleting the citation.
