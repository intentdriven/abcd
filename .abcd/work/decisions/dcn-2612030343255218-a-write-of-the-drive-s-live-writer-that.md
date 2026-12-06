---
id: dcn-2612030343255218
slug: a-write-of-the-drive-s-live-writer-that
date: 2026-12-03
---
2026-12-03 — A write of the drive's live writer that fails or is short leaves nothing standing, forgets the printed lines it would write again after a resize, and the next draw or close leads with a colour reset and a new row (ESC [ 0 m, CR, LF) followed by a delete of the rows below, never an erase below the cursor, which spc-2611251805244246 rules out: the ESC ends an escape the failed write cut, the reset ends a colour it left on, and the new row keeps what follows off what it left part-way along a row. Cost: a copy of the old region the failed write did not reach may stay above. To reverse: evidence that a terminal ignores an ESC inside a cut escape.
