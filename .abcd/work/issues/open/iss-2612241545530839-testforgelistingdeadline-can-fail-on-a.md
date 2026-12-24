---
schema_version: 1
id: "iss-2612241545530839"
slug: "testforgelistingdeadline-can-fail-on-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "repairing the clock of TestBehindInMergeQueueRepository, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread_test.go"
remedy: "Note in the fake forge when each listing call arrives, as it now does for its api calls, compare the listing's deadline with that arrival, and judge the hung listing by how long the fake forge held it."
---

TestForgeListingDeadline can fail on a busy machine because its time limits count git work. The test, in internal/core/autonomy/owedread_test.go, holds the pull-request listing to its deadline within one second, measured from before the whole read, and holds the whole hung read to 5 s. The git work the read does before it asks the forge counts against both. TestBehindInMergeQueueRepository had the same fault and failed a full preflight that way on 24 December 2026 (iss-2612241300049764); this test was found by reading and has not been seen to fail.
