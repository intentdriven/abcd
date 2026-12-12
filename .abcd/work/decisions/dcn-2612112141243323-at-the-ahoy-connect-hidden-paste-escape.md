---
id: dcn-2612112141243323
slug: at-the-ahoy-connect-hidden-paste-escape
date: 2026-12-11
door: two-way
risk: low
reverse: "Restore readHiddenLine's byte-for-byte keep and term.ReadHidden from 4d5de1c."
on_auto: true
---
2026-12-11 — At the ahoy connect hidden paste, escape sequences that arrive with other bytes (CSI and SS3 keys, bracketed-paste markers) and control bytes are dropped, Ctrl-U clears the line, and an ESC followed by an ordinary byte loses the ESC alone; only an ESC that arrives alone, with nothing in the escape wait, means back. This replaces the earlier ruling that an ESC with bytes after it stays part of the paste. term.ReadHidden, which had no production caller left, is removed and its tests run on ReadHiddenBack. Grounds: the ruthless review of 4d5de1c: no key holds an ESC or a control byte, so keeping them only made the store refuse the key.
