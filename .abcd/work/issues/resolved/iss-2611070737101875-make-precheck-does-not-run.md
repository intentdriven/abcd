---
schema_version: 1
id: "iss-2611070737101875"
slug: "make-precheck-does-not-run"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "follow-up list from a release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Add both audit tests to precheck's named list beside the launch command-surface test; read the hermetic scan's speed first to confirm it fits precheck's minutes budget."
refines: [iss-2611061656036069]
resolution: "Fixed by 874b5e93f, first released in v0.17.0; checked against main at 6f268a0 on 2026-12-01."
impact: fix
shipped_in: v0.17.0
resolved_by:
  commit: "874b5e93f40adfc414a1ccefdc8b89f3323fae61"
---

make precheck does not run TestTestGitCallsAreHermetic (internal/gittest) or TestNoPrivateDelimiterCompare, so a test file spawning git outside the helper cost a 91-minute preflight and the delimiter test cost another 64-minute one. Both are cheap audits that precheck exists to run first.
