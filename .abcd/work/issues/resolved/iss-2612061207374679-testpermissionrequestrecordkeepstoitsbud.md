---
schema_version: 1
id: "iss-2612061207374679"
slug: "testpermissionrequestrecordkeepstoitsbud"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "release cut of 6 December 2026, nightly CI on main"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_permission_request_budget_test.go"
remedy: "Give the stuck augmenter a started channel closed on entry to ScanContext, and assert the cancel only when it started; when it did not, assert instead that no scan was started past the budget, so both legal orders pass and a hook that leaves a started scan running still fails."
resolution: "the stuck augmenter now says when its run starts: a started run must be told to stop, an unstarted one must not start after the hook returns, and a budget spent before any scan pins the second order"
impact: internal
---

TestPermissionRequestRecordKeepsToItsBudget failed on the 6 December nightly's macOS shard: the augmenter's run was not told to stop when the budget ran out. Since the fix that starts no secret scan once its time is spent (487f9e3ac), a slow runner whose built-in scan uses the whole 300ms budget never starts the stuck augmenter at all, so the test waits five seconds for a cancel that cannot come. The hook behaved as it should; the test assumes the augmenter started.
