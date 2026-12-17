---
schema_version: 1
id: "iss-2612161025185916"
slug: "the-guard-s-host-held-reading-refuses-as"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/hostheld.go"
remedy: "keep the text of a double-bracket test out of the arithmetic reading, by tracking an open double-bracket test in heldScan and reading a double paren inside it as a regular expression's groups, with a fail-first plain row for the version-number pattern and a held row for a real arithmetic command after the test closes"
---

the guard's host-held reading refuses as unreadable a double-bracket test whose regular expression opens with two groups and escapes a character before the first group closes, for example a pattern matching a dotted version number with a repeated group of digits and an escaped dot: the reading tries the two open parens as arithmetic, meets the backslash, which the arithmetic allowlist refuses, and stops, though no shell reads arithmetic inside a double-bracket test; the same pattern without a backslash reads clean
