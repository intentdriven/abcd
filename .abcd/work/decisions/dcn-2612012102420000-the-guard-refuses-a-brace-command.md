---
id: dcn-2612012102420000
slug: the-guard-refuses-a-brace-command
date: 2026-12-01
---
2026-12-01 — The guard refuses a brace command substitution, `${ …; }` or `${| …; }` (a `${` followed by a blank, a tab, a newline or `|`, read past any backslash-newline as bash reads it), in every mode and wherever a shell expands a `${`, at the `${` itself, under its own reserved id brace-command-substitution, naming `$(…)` as the form to write instead. Grounds: only bash 5.3, ksh93 and mksh run its body as commands, and every other shell refuses the form as a bad substitution, so the refusal refuses no valid ordinary expansion; `$(…)` runs the same commands in every shell; and a refusal needs no parse of the body to the brace that closes it. To reverse: read the body as commands, following it as a `$(…)` is followed, and take the shape off the guard's shape list.
