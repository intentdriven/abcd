---
id: dcn-2612050947337992
slug: the-board-s-machine-readable-form-keeps
date: 2026-12-05
---
2026-12-05 — The board's machine-readable form keeps the drive's checkout block, and the docs say so instead of claiming the board does not show it. Grounds: the board's --json encodes the whole stored drive value, as abcd implement status --json does; both are local reads of a file in the person's own checkout, and the reason for keeping the kind and the count apart from the sentence and the paths is the view by login, which publishes on origin and is not built here. The board's two drawn views do not draw the block, which is what the spec's ruling covers. To reverse: drop Checkout from the value boardDrive encodes, extend TestTheBoardDoesNotShowTheCheckoutBlock to --json, and restore the two sentences in commands/drain.md and the drain chapter.
