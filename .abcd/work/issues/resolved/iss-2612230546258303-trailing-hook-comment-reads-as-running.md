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
resolution: "A trailing comment that follows a blank, ; or & is cut before a commit-msg hook's text is read, so naming the check or its saved copy there no longer counts as running it. The cut is not made, and the line stays as written, in these cases: a quote of either kind, or a ${ brace, is still open at its end (one apostrophe inside the comment is enough to leave that so); or, ahead of the comment, the line holds a backtick that no single quotes enclose, a $( between double quotes, or a $'...' string. The reading does not follow nested or multi-line quoting or substitution, so a check can be missed or a comment kept."
impact: fix
resolved_by:
  commit: "8fa041addb5f65bc62ac7dcc13b97e7bc4b2b8ac"
---

A trailing comment in a commit-msg hook counts as the hook running the check. Only lines that start with # are dropped before the text is read, so exit 0 # later; abcd lint outbound is read as running abcd lint outbound, and exit 0 # was: hooks/abcd-commit-msg is read as calling the saved copy of the check. Neither hook runs any check, yet a repository that opted in sees no outbound.hook_foreign note from abcd ahoy, so nothing says that commit messages go unchecked. At 535abc1479, temporary table cases in TestAForeignHookThatRunsTheCheckIsNotReported showed the note missing for both, and raised as it should be for exit 0 # abcd lint outbound, which has no separator before the command. Read from the code and not run: the same reading tells an install with the opt-in that such a hook already runs the check itself, and for the first form no copy of the check is saved for the hook to call.

## Grounds

- pursued: naming the check in a plain trailing comment no longer silences the foreign-hook note; a hook that names it only in a comment after a blank, ; or &, on a line with no quote or backtick character, substitution or expansion, still drawing none would show it wrong
