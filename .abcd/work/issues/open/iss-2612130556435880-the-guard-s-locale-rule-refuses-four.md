---
schema_version: 1
id: "iss-2612130556435880"
slug: "the-guard-s-locale-rule-refuses-four"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "guardnul-1209 reviews at 159a720"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/locale.go"
remedy: "Judge a -c string after a shell word the line does not fix as its own segments, as for a fixed shell; consult segment.casePattern and segment.arrayOf before marking a word; read a := default's literal value as an assignment's value; and add the four allowed lines as rows of TestLocaleUTF8OrCIsAllowed."
---

The guard's locale rule refuses four kinds of line that set no non-UTF-8 locale. A -c string after a shell held in a variable is read as one assignment word, so "$SHELL" -c 'LC_ALL=C sort f' is refused, while bash -c with the same string is allowed and commands/guard.md says a -c string is an argument; a case pattern (case "$kv" in PATH=*) ;; LANG=*) ;; esac) and an array element (arr=(LANG=x LC_ALL=y)) are read as assignments; and a default that sets a UTF-8 locale (: "${LANG:=C.UTF-8}") is refused as a value the guard cannot read. TestLocaleUTF8OrCIsAllowed also holds no row for $EDITOR file, $CC -DLANG=C foo.c, coproc cat or function f { echo LANG=x; }, which main allows. Found by the guardnul-1209 reviews at 159a720. LANG=en_US with no character set stays refused, rightly, since that locale is not UTF-8.
