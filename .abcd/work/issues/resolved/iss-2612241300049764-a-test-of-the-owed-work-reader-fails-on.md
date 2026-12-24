---
schema_version: 1
id: "iss-2612241300049764"
slug: "a-test-of-the-owed-work-reader-fails-on"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "a full preflight on a loaded machine, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread_test.go"
remedy: "Note the time in the fake forge when each call arrives and compare that call's deadline with it. Judge the hung read by how long the fake forge held the call, not by the time of the whole read."
resolution: "The fake forge now notes when each call arrives, and the test compares that call's deadline with its own arrival, so git work before the call no longer counts. A hung rules read is judged by how long the fake forge held it. With a delay put in front of the forge read, the old check failed and the new one passes."
impact: internal
resolved_by:
  commit: "342e95d0d5853d1bdaa7880f9b7861aaf30e4da9"
---

a test of the owed-work reader fails on a busy machine, because its time limit counts git work. TestBehindInMergeQueueRepository in internal/core/autonomy/owedread_test.go checks that each forge read has a deadline within its own limit plus one second, and measures that from the start of the whole read. The git work done before the forge is asked counts against it. In a full preflight on 24 December 2026 one case measured 2.61 s against the 1.3 s allowed and failed, though the read had its deadline. The change under test touched only .abcd/, so the failure said nothing about it. The 5 s limit on the whole read, a few lines above, has the same weakness.
