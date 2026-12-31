---
schema_version: 1
id: "iss-2612301311260433"
slug: "a-codex-place-that-waits-on-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the change that joins connected reviews and Codex places in a build"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/codex_place.go"
remedy: "Ask the rule on files before the allowance wait holds a place, and where it fails give the place to the host at once."
---

A Codex place that waits on the allowance or the sign-in is not asked the rule on files until the wait ends. Where a setting changed mid-run breaks that rule while Codex already waits for another lane, the Codex review and the connected review both stand until that time, though the place could go to the host at once.
