---
schema_version: 1
id: "iss-2612112330129476"
slug: "the-guard-locale-refusal-does-not-follow"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/locale.go"
remedy: "Refuse a marked operand of read, mapfile, printf -v and export, follow namerefsTo for LC_ALL, LC_CTYPE and LANG as namesIFS does for IFS, and read a wrapper or declarer named by a glob (e?v LC_ALL=…, expor? LANG=…) through commandNamed."
---

The guard locale refusal does not follow a locale name the line reaches only through an expansion or a nameref. read "$n" after n=LC_ALL, read "$(echo LC_ALL)" and export "$(echo LC_ALL)=ja_JP.SJIS" pass, because namesAssigned counts only an operand that is a plain name; declare -n R=LC_ALL then R=ja_JP.SJIS passes, because the assignment names R. Each sets the locale in bash, which then reads a high byte and the backslash after it as one character. Both are lines built to pass, inside the mistake-filter bound, so dcn-2612112130439811 states them as a limit.
