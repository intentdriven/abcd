---
schema_version: 1
id: "iss-2612230546258303"
slug: "trailing-hook-comment-reads-as-running"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "run-2612230527413256"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/outbound_hook.go"
remedy: "Have hookCode cut trailing comments too (a # that starts a word outside quotes and outside a braced expansion) before either reading, with table cases for the separator form and the chained-copy form"
---

A trailing comment in a commit-msg hook counts as the hook running the check. Only lines that start with # are dropped before the text is read, so exit 0 # later; abcd lint outbound is read as running abcd lint outbound, and exit 0 # was: hooks/abcd-commit-msg is read as calling the saved copy of the check. Neither hook runs any check, yet a repository that opted in sees no outbound.hook_foreign note from abcd ahoy, so nothing says that commit messages go unchecked. At 535abc1479, temporary table cases in TestAForeignHookThatRunsTheCheckIsNotReported showed the note missing for both, and raised as it should be for exit 0 # abcd lint outbound, which has no separator before the command. Read from the code and not run: the same reading tells an install with the opt-in that such a hook already runs the check itself, and for the first form no copy of the check is saved for the hook to call.
