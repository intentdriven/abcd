---
id: dcn-2611291045341738
slug: a-drive-reports-its-counts-across-every
date: 2026-11-29
---
2026-11-29 — A drive reports its counts across every drain it worked: each ended drain's counts are folded into a total as the drive goes on past it, and the end's result and the state's lane counts read that total plus the drain in work (terminal.driveCounts). Lanes, pull requests, hand-backs, judgements and spend are summed; the rule's flags and the issues passed over are the last move's, since each move reads them afresh from the ledger. Grounds: after an empty look the last drain holds nothing, so reading it alone reported zero for a drive that had landed work. Reverse by reading t.last.Counts in lanes() and ended().
