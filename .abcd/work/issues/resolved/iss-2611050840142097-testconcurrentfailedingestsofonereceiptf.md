---
schema_version: 1
id: "iss-2611050840142097"
slug: "testconcurrentfailedingestsofonereceiptf"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "coordinating build lanes, 2026-11-05"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/intent/create.go"
remedy: "Raise the production wait well past 5 seconds, to a bound a loaded runner does not reach. A test holds the lock past 5 seconds and asserts the waiter still gets it."
resolution: "the intent store's mint lock wait is raised from 5 s to 30 s (dcn-2611300251251370), with a test that a writer waits out a holder kept past 5 s"
impact: fix
---

TestConcurrentFailedIngestsOfOneReceiptFileOneIssue (internal/core/capture/auditowed_test.go) failed on a macOS shard with 'could not acquire mint lock within 5s', and its queue entry was dropped with no defect behind it. Four concurrent ingests contend for the intent store's mint lock, whose wait is a fixed 5 seconds (mintLockTimeout in internal/core/intent/create.go), and on a loaded runner a holder can outlast it. The wait is the production default, so a real ingest on a loaded machine can lose the same race.
