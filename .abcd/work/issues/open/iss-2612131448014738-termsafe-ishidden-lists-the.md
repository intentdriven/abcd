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
remedy: "Widen termsafe.IsHidden to every format control (unicode.Cf), the variation selectors, U+2065-U+206F, the Hangul fillers and U+FFFC, with a table test per range, and check each caller still accepts the text it must; then drop the receipt writer's local invisibleRune in favour of it."
---

termsafe.IsHidden lists the bidirectional and zero-width runes but misses the other invisible ones: the variation selectors U+FE00-U+FE0F and U+E0100-U+E01EF, the deprecated format range U+2065-U+206F, the Hangul fillers U+115F, U+1160, U+3164 and U+FFA0, and U+FFFC. Every caller that refuses or escapes hidden runes through it lets those through, so text can carry runes that draw nothing or change how their neighbours draw.
