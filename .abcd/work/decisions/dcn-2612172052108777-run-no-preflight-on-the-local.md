---
id: dcn-2612172052108777
slug: run-no-preflight-on-the-local
date: 2026-12-17
on_auto: true
---
2026-12-17 — Run no preflight on the local records-1217c head while the away stop check asks for one. Its one commit, 6a613cfaa6, rides origin/cuttiming-1217 in PR 2167, whose preflight at 92c8c3dc10 passed and minted a receipt, so another whole run would check nothing new and would take this session's next preflight turn (it runs them one after another) ahead of heldclock and records-1217b. The spent lane is cleared by abcd sweep --apply, queued for the person because the guard leaves the delete to them; the stop check's blind spot is iss-2612172040468454. Reverse by running make preflight on that head if PR 2167 is closed unmerged.
