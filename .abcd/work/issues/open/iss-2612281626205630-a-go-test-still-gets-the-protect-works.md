---
schema_version: 1
id: "iss-2612281626205630"
slug: "a-go-test-still-gets-the-protect-works"
severity: "nitpick"
category: "inconsistency"
source: "review-followup"
found_during: "review of the write protection"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_narrow.go"
remedy: "Drop WorksEnv in TestEnv beside the other two, correct the comment, and have the test set and look for all three"
---

A comment says a go test sees the same environment wherever it runs, and one of the gate's variables still reaches it. TestEnv (internal/core/implement/load_narrow.go) drops writewall.ProtectEnv and writewall.SkippedEnv and says the write protection's two variables are the gate's and the proof's alone; there is a third, ABCD_PROTECT_WORKS (writewall.WorksEnv), which the gate sets for what it starts and TestEnv passes on to a go test. TestAGoTestIsNotToldToProtect (internal/surface/cli/implement_load_protect_test.go) looks for the two older names only.
