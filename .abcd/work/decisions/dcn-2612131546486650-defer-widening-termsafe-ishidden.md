---
id: dcn-2612131546486650
slug: defer-widening-termsafe-ishidden
date: 2026-12-13
door: two-way
files: [".abcd/work/issues/open/iss-2612131448014738-termsafe-ishidden-lists-the.md", "internal/core/lint/receiptwrite.go"]
on_auto: true
---
2026-12-13 — Defer widening termsafe.IsHidden (iss-2612131448014738) past the receipts-1213 branch. The finding: the shared helper misses the variation selectors, the default-ignorable code points, U+2800 and U+FFFC, and two local predicates named invisibleRune, in landing and in the receipt writer, each hold a different wider set. The reason: the helper has eight other call sites in decisions, landing, report and statusline, each of which must be checked to still accept the text it must, and none is in this branch's footprint. This branch's own route is closed locally: the receipt writer refuses the whole default-ignorable class by Unicode property, the tag and selector block, U+2800 and U+FFFC before anything is written. The issue's remedy names the property and both copies for the change that unifies them.
