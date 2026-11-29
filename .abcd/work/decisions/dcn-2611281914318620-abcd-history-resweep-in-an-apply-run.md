---
id: dcn-2611281914318620
slug: abcd-history-resweep-in-an-apply-run
date: 2026-11-28
---
2026-11-28 — abcd history resweep, in an apply run, holds each store writer's own lock across the re-read of a file, the comparison with the bytes it read and the atomic rename, and skips a file that changed; this replaces dcn-2611281901212975, which held no lock. The locks: the lock file beside a transcript lane's records (history.WithRecordsLock, the one capture, drain and migration take), a findings root's lock (findings.Store.WithLock), and the flock on abcd's home folder the memory notes' writer takes (memnote.WithMachineLock). The records at the earlier transcript location and the private idea verdicts take none: their only writers are the move off that location and an exclusive create that never rewrites. Grounds: a rewrite between a writer's read and its write would otherwise replace that writer's change. To reverse it: drop the lock argument from each store in internal/core/remask, leaving the re-read and compare.
