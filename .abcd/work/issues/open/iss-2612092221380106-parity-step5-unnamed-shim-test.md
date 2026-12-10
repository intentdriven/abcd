---
schema_version: 1
id: "iss-2612092221380106"
slug: "parity-step5-unnamed-shim-test"
severity: "minor"
category: "documentation"
source: "plan-review"
found_during: "Fable review of the itd-22 harness-portability plan (spec spc-2612090343258694) at ae63e9a, 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hooks_selfprovision_test.go"
remedy: "Name the test in step 5's tests and say which rows change and to what."
---

Step 5 of the harness-portability spec changes what the reference pre-tool and prompt shims do with no plugin root (hold instead of exit 0 silently), but names no existing test it breaks: TestBinaryHooksExitQuietlyWithoutAPluginRoot (internal/surface/cli/hooks_selfprovision_test.go:50-51, :299) pins exit 0 and empty stderr for both rows, so a builder drops two rows with no sentence for a reviewer to hold the edit to.
