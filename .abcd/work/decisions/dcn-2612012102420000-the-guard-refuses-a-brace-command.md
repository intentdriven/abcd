---
id: dcn-2612012102420000
slug: the-guard-refuses-a-brace-command
date: 2026-12-01
---
2026-12-01 — The guard refuses a brace command substitution, `${ …; }` or `${| …; }` (a `${` followed by a blank, a tab, a newline or `|`), in every mode and wherever a shell expands a `${`, under its own reserved id brace-command-substitution, naming `$(…)` as the form to write instead. Grounds: in every shell before bash 5.3 the form is a bad substitution, so the refusal refuses no valid ordinary expansion; `$(…)` runs the same commands in every shell; and a refusal needs no parse of the body to the brace that closes it. To reverse: read the body as commands, following it as a `$(…)` is followed, and take the shape off the guard's shape list.
