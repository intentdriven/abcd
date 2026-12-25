---
id: dcn-2612240114450264
slug: in-a-script-the-command-line-runs-a
date: 2026-12-24
door: two-way
risk: low
reverse: "Revert the change that narrowed the script reading; no stored state changes."
files: ["internal/core/guard/scriptguess.go"]
on_auto: true
---
2026-12-24 — A project's own wrapper runs, and a script that spells out a dangerous command is still refused. This narrows decision 5 of adr-2610091150447054, and for scripts dcn-2609250000000015 and dcn-2609250000000016. Grounds: decision 2 of adr-42 and that record's opening, that the guard is a filter for mistakes by a cooperating agent, and a refusal nobody can follow stops honest work (iss-2612232037339598).
