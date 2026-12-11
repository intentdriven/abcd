---
id: dcn-2612112010002793
slug: at-the-ahoy-connect-key-paste-a-lone-esc
date: 2026-12-11
door: two-way
risk: low
reverse: "Point connectReadHidden back at term.ReadHidden, drop the ListError branch in pickModel and the Said fields."
on_auto: true
---
2026-12-11 — At the ahoy connect key paste a lone ESC goes back a step: term.ReadHiddenBack reads in raw mode and, after an ESC that arrives alone, waits up to a tenth of a second (VMIN 0, VTIME 1) for more bytes; none means back, and any keep the ESC and what followed as part of the paste. A 401 or 403 at the model list is a refused key (oracle.VerifyError with KeyRefused and no model), so the key is asked again with the other answers kept, and each retry line shows the service's own reason, scrubbed and sanitised, in grey beneath it. Grounds: fix round rulings 4 and 5 and note C.
