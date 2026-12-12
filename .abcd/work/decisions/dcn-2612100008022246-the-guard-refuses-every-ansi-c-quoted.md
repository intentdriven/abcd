---
id: dcn-2612100008022246
slug: the-guard-refuses-every-ansi-c-quoted
date: 2026-12-10
on_auto: true
---
2026-12-10 — The guard refuses every ANSI-C quoted string with a control escape (\cX), not only one that decodes to NUL. Grounds: zsh 5.9 does not decode \cX in $'...' and keeps the text cX, while bash decodes it to a control byte. The guard reads a word one way and the host shell runs it another, so any such word can name a different path than the one the guard judged. The escape has almost no legitimate use in an agent's command, and printf '\001' gives the same byte in both shells. Reverse by narrowing the guardnul entry back to decoded NUL, if a real command is refused and zsh is shown to decode \cX.
