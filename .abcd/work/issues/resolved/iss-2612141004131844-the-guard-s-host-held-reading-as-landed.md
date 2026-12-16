---
schema_version: 1
id: "iss-2612141004131844"
slug: "the-guard-s-host-held-reading-as-landed"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard"
remedy: "refuse an apostrophe inside a double-quoted dollar-brace or arithmetic as unreadable rather than choose a shell's reading, record a group closed by a second closing brace, and give the panic case a 2 s deadline and the prefer-result test a wider window, each with a fail-first test"
resolution: "the held reading refuses as unreadable an apostrophe in arithmetic, quoted or not and in an unquoted here-document body too, one in a brace expansion within double quotes or arithmetic, a double quote in arithmetic whose string runs over a close paren or a command's end, and square-bracket arithmetic anywhere; records a brace group closed after an inner one; and its deadline tests no longer race the clock"
impact: fix
resolved_by:
  commit: "b7370e6494"
---

the guard's host-held reading, as it stands on branch heldguard-1214 at 1f7acb3334 (this record lands after that branch), leaves review notes open: an apostrophe inside a double-quoted dollar-brace is read the zsh way and may differ under bash; the quoting context does not reach arithmetic; a brace group closed straight after an inner group's closing brace loses its redirection; an attended call can wait up to 2 s on a stalled reading; and two cli tests depend on a 20 ms deadline and a 10 ms sleep

## Resolution

Four of the five notes are fixed on branch heldread-1216. A second review round found that the first fix covered only arithmetic inside double quotes, while shells read every arithmetic as if double-quoted; the follow-up commit refuses an apostrophe in any arithmetic and reads the brace expansions in it in double-quote context. A third round found the same hiding with the other quote character and in square-bracket arithmetic: a double quote in arithmetic is a character to zsh and opens a string to bash, so one whose string runs over a close paren or a command's end is now refused, while a quoted operand reads on; and square-bracket arithmetic, which the reading never read and both shells deprecate, is refused wherever the text holds it. An apostrophe in a brace expansion directly in an unquoted here-document body is not refused, and need not be: the body is read character by character, so nothing in it is passed over.

The fifth note, an attended call waiting up to 2 s on a stalled reading, stands by design. The registry's verdict is decided before the reading starts, a bounded reading of the longest text it takes finishes in a small fraction of the deadline, and a shorter deadline would refuse plain commands on a machine under load or a process stalled on a suspend; two seconds is short beside the hours a held command waits, and only a reading that stalls ever costs it.
