---
id: dcn-2612160929506311
slug: the-shell-guard-s-host-held-reading
date: 2026-12-16
on_auto: true
---
2026-12-16 — The shell guard's host-held reading treats arithmetic as an allowlist rather than a list of hazards: inside an arithmetic expansion or command, a double-quoted span reads on only when, outside its substitutions, it holds word characters and spaces alone; a backslash, an apostrophe, or a dollar sign followed by a line continuation makes the line unreadable; and square-bracket arithmetic is refused where a reader meets it live, at every depth, never in single-quoted or escaped text. Three review rounds each found a new character the hazard list missed, because zsh and bash read arithmetic apart, while the allowlist keeps the common quoted operands readable and costs only arithmetic no one writes by hand. Refs iss-2612141004131844.
