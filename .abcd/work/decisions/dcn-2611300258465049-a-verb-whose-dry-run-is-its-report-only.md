---
id: dcn-2611300258465049
slug: a-verb-whose-dry-run-is-its-report-only
date: 2026-11-30
---
2026-11-30 — A verb whose dry run is its report-only run without --apply (capture migrate, sweep, reserve --sweep) keys its call without --apply, so that report and the --apply run it admits are one call, and the report names the --apply run as real_run; ahoy worktree prune keeps --dry-run as its dry run, and its --yes, which names worktrees rather than confirming, is part of the call and is typed back once a name (iss-2611281623098395 step 2). Grounds: the preview of these verbs existed before the gate under the plain run, and a second preview flag would leave two ways to look and the familiar one admitting nothing; leaving out only a boolean --apply on a verb with no --dry-run keeps a future verb with both flags keyed as before, and a boolean --yes stays the confirmation step 1 left out. Reverse: edit previewKeyless and previewByApply in internal/surface/cli/previewgate.go.
