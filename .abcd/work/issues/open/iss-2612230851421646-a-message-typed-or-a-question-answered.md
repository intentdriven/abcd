---
schema_version: 1
id: "iss-2612230851421646"
slug: "a-message-typed-or-a-question-answered"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/mode/question.go"
remedy: "Pass the hook's session id to ResetOnAnswer. Where the session file names a different session that is still live, or liveness cannot be read, leave the mode and both files. Reset as today where that session has ended, no session file is honoured or the id is empty. Test: live session A marks a question, session B resets, and the mode stays; once A has ended, B's reset works."
---

A message typed, or a question answered, in one session resets the mode and clears the open-question marker while another session in the same checkout is still waiting for an answer. Both status lines then say nobody is waited on. ResetOnAnswer in internal/core/mode/question.go takes no session id and never reads which session asked, and neither the prompt hook nor the question-answered hook in internal/surface/cli/cli.go passes one. The marker is also a single slot per checkout. Any prompt event does it, one the host makes itself included, such as a background task's report, so it can happen with nobody typing. It needs two sessions in one checkout. Only the status badge is affected, not the question or the landing gates. Found by reading the code. Related: dcn-2611281231066048 covers only the session-start reset; iss-2612100728567981 is a different race.

## Note, 26 December 2026

With several sessions in one checkout that day, three question drafts were refused after another session had reset the state. The harm therefore reaches past the status badge, further than the paragraph above allows.

The word is read in two more places than the badge. `abcd guard question` and the question hook take it from `questionState` in `internal/surface/cli/guard_question.go`, and the plain-words rule for a numbered header follows it, so a draft for the product thinker checked under `managed` skips that rule. The question writer also refuses when the person it was handed differs from the mode, or when the mode names nobody in a checkout that shows the badge (`agents/question-drafter.md`, When you refuse). The status line reads the same word (`internal/core/statusline/compose.go`).

The state is one file, `.abcd/.work.local/mode`, with one `question_open` marker and one `question_open_session` file beside it, all held per worktree. The comment on `FileRelPath` in `internal/core/mode/mode.go` says concurrent sessions do not overwrite each other, which is true only where each has a worktree of its own. In a shared one, going by the code and not reproduced:

- `abcd mode <state>` run by one session replaces the word another set for its question;
- a question admitted in a second session rewrites the marker and the session file of the first;
- a second session's question without abcd's header marks the word in force as its own to reset (`markUncheckedOpen`), so its answer resets what the first session set.

The remedy above keeps one session's answer or message from resetting while a different, live session is named in the session file. It does not cover the last two cases, where that file has been rewritten to name the second session, nor a plain set from another session. Those three cases now have their own open issue, iss-2612261711122657, which proposes holding the state per session. Resolving this one does not close them.
