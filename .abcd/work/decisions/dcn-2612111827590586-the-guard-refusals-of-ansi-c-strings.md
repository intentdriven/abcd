---
id: dcn-2612111827590586
slug: the-guard-refusals-of-ansi-c-strings
date: 2026-12-11
door: two-way
reverse: "Narrow the refusal back to the escapes dcn-2612100107381500 lists, if a real command is refused and the shells are shown to read the escape alike."
files: ["internal/core/guard/tokenize.go", "internal/core/guard/hostunreadable.go"]
on_auto: true
---
2026-12-11 — The guard refusals of ANSI-C strings widen to an allow-list: an escape in a $'...' string is accepted only when bash 5.3, bash 3.2 and zsh 5.9 decode it alike, and every other escape is refused under the existing ids, ansi-c-decoded-nul for one that decodes a NUL and ansi-c-control-escape for the rest. Widens dcn-2612100107381500, which listed the escapes that differ: review of 1cdafeb2f3 found more (an unknown escape such as \- that zsh decodes and bash keeps, \x and \u with no hex digit, which zsh reads as a NUL, the braced \x{HH} only bash reads, and a \U value past the last code point), so no list of differences could be shown complete. The list: \a \b \e \E \f \n \r \t \v, an escaped backslash, double quote, single quote or question mark, an octal escape, \x with one or two hex digits, and \u with four hex digits naming a code point that is not a surrogate; a value that is a NUL stays refused. Measured on 11 Dec: bash 3.2.57 keeps \u with fewer than four digits and every \U as text, so those are off the list.
