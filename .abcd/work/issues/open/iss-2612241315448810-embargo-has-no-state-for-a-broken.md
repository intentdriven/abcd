---
schema_version: 1
id: "iss-2612241315448810"
slug: "embargo-has-no-state-for-a-broken"
severity: "minor"
category: "future-work-seed"
source: "plan-review"
found_during: "plan review of itd-149, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/embargo/state.go"
remedy: "Add a broken state to the embargo store that a person sets with the reason, shown first on the board, whose page says what changes: the fix is landed and released without waiting for the others, and the advisory is published as soon as the fix is out"
---

abcd embargo has no state for an embargo that broke, when a private hole becomes public before its fix is released; itd-2610112239022766 left the broken state to a later record and only the draft itd-149 stood for it
