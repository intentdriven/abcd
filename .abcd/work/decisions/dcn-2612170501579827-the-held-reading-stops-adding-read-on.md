---
id: dcn-2612170501579827
slug: the-held-reading-stops-adding-read-on
date: 2026-12-17
door: two-way
risk: low
reverse: "Narrow a refusal back to a read-on exception, with probes and a table row per line it admits."
files: ["internal/core/guard/hostheld.go"]
on_auto: true
---
2026-12-17 — The held reading stops adding read-on exceptions that copy zsh's grammar by hand, and refuses as unreadable wherever it cannot be sure. That covers a comment opened inside a command substitution or a conditional, a line continuation before a parameter expansion or a parenthesis, a zsh process substitution anywhere in an unquoted expansion, and a glob group holding a comment mark. Grounds: twelve review rounds each closed the named gaps and opened new false allows through the exceptions themselves, so the reading did not converge, and a refused line costs one rewrite while a false allow stalls an unattended run for hours. The read-on exceptions kept are the ones whose probes show no shell runs code there: a conditional regex group, the alternatives group, the function body, and the empty default in parentheses at a word's start.
