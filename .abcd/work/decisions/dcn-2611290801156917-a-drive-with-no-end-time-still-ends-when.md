---
id: dcn-2611290801156917
slug: a-drive-with-no-end-time-still-ends-when
date: 2026-11-29
---
2026-11-29 — A drive with no end time still ends when its drain finds nothing eligible; only a bounded drive waits on an empty ledger (spc-2611251810508418 step 5). Grounds: a wait with no bound would run forever, against condition 3 of adr-2610222222326104, and the same split already holds for outages and origin (dcn-2611282046227426); every drive the command starts is bounded since step 3, so only callers that pass no bound keep the old ending. Reverse by dropping the bounded() test in terminal.drainEnded and setting DrainOptions.waitsOnEmpty for every drive.
