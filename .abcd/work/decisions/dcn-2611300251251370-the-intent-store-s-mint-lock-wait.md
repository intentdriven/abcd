---
id: dcn-2611300251251370
slug: the-intent-store-s-mint-lock-wait
date: 2026-11-30
---
2026-11-30 — The intent store's mint lock wait (mintLockTimeout in internal/core/intent/create.go, also the deadline of WithLedgerThenMintLock) is 30 seconds, up from 5 (iss-2611050840142097). Grounds: at 5 seconds four concurrent receipt ingests on a loaded macOS runner lost the lock with no defect behind the loss, and the wait is the production default, so a real ingest on a loaded machine loses the same race; every holder of the lock is one short record write, so only a stuck holder reaches 30 seconds, and the cost of the longer bound is that a stuck holder is reported 25 seconds later. Tests that exercise contention set their own short wait (300 ms), so the suite does not slow. The other stores' mint locks (decide, decisions, spec) keep 5 seconds; this decision does not move them. Reverse: set mintLockTimeout back to 5 * time.Second and drop TestCreateFromTextWaitsOutAHolderPastFiveSeconds, or pick another figure and move that test's 5.5 s hold to stay just past the old bound.
