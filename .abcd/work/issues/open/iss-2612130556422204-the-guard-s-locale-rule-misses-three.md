---
schema_version: 1
id: "iss-2612130556422204"
slug: "the-guard-s-locale-rule-misses-three"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "guardnul-1209 reviews at 159a720"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/locale.go"
remedy: "Where zsh's print is read, take a short cluster whose text after its first v is a locale name as print -v of that name; step for NAME do and select NAME do in the walk, and zsh's short-form bodies and always blocks; add each line to TestLocaleOffUTF8IsRefused."
---

The guard's locale rule misses three spellings that set a non-UTF-8 locale. zsh's print with the variable's name glued inside a short option cluster (print -rvLANG -- ja_JP.SJIS) is not read, while the spaced form print -rv LANG is refused; a for or select loop written with no separator before do (for x do LANG=ja_JP.SJIS make; done) leaves its body unread, while for x; do is refused; and zsh's short forms and always block (if [[ -n x ]] { LC_ALL=ja_JP.SJIS make }, and { : } always { LC_ALL=ja_JP.SJIS make }) are not walked into. Each line is allowed on main. Found by the guardnul-1209 reviews at 159a720; each is inside the mistake-filter bound of adr-42, beside the expansion and nameref routes iss-2612112330129476 holds.
