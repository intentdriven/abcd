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
