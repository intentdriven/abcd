---
id: dcn-2612042013239359
slug: the-status-line-keeps-its-last-payload
date: 2026-12-04
---
2026-12-04 — The status line keeps its last payload (model, effort, both usage windows with their resets, the checkout's root commit, the time) only on a refresh whose payload carries the context share, beside that share in the session's fill file, through one widened writer (rules.WriteFillRecord) that stays the verb's single admitted write. Grounds: the share is the one field every fill file holds and the prompt hook needs, so the file's meaning and its reset on compaction stay as they were, and the read-only guard keeps admitting exactly one write. A window's reset is read from Unix seconds or an RFC 3339 string and dropped in any other form, never failing the payload. To reverse: write the record on every managed refresh with a null share, which older readers already treat as no fill file, and widen the reset parser.
