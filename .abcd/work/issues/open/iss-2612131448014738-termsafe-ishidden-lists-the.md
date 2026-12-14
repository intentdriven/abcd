---
schema_version: 1
id: "iss-2612131448014738"
slug: "termsafe-ishidden-lists-the"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/termsafe/termsafe.go"
remedy: "Give termsafe one predicate for a rune that draws nothing, by Unicode property rather than a hand list: unicode.Cf, unicode.Variation_Selector and unicode.Other_Default_Ignorable_Code_Point, with the tag and selector block U+E0000-U+E0FFF whole, U+2800 and U+FFFC; hold it with a table test per property and range, check each caller of termsafe.IsHidden still accepts the text it must, then replace the two local copies with it: invisibleRune in internal/core/landing/delta.go and invisibleRune in internal/core/lint/receiptwrite.go."
---

termsafe.IsHidden lists the bidirectional and zero-width runes but misses the other invisible ones: the variation selectors U+FE00-U+FE0F and U+E0100-U+E01EF, the default-ignorable code points (U+2065, the Hangul fillers U+115F, U+1160, U+3164 and U+FFA0, the Khmer inherent vowels U+17B4 and U+17B5, U+FFF0-U+FFF8, and the unassigned runs U+E0080-U+E00FF and U+E01F0-U+E0FFF), the braille blank U+2800 and U+FFFC. Every caller that refuses or escapes hidden runes through it lets those through, so text can carry runes that draw nothing or change how their neighbours draw.

Two local predicates now cover more than the helper, each a different set: invisibleRune in internal/core/landing/delta.go (Cf, the variation selectors and the default-ignorable property, with IsHidden) and invisibleRune in internal/core/lint/receiptwrite.go (that set, the block U+E0000-U+E0FFF whole, U+2800 and U+FFFC). One shared predicate in termsafe ends the drift between the three.
