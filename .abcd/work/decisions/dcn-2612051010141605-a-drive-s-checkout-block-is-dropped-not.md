---
id: dcn-2612051010141605
slug: a-drive-s-checkout-block-is-dropped-not
date: 2026-12-05
---
2026-12-05 — A drive's checkout block is dropped, not reworded, once the drive reads stopped (iss-2612051001121350, the fourth note of the review at 709035096): the reader returns no block for a drive gone without a word or stopped on its own last line, so implement status and every --json show none. Rewording it as of the drive's last write was the alternative; it was not taken because the block is only as current as the drive's last fast-forward, nothing refreshes it once the drive no longer runs, a person who has pulled since would still read a checkout behind, and no doc promised the block outlives the drive. The drive's own terminal still said the decline when it happened, and the next drive's first fast-forward sets the block afresh.
