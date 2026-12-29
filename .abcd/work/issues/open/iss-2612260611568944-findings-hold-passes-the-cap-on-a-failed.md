---
schema_version: 1
id: "iss-2612260611568944"
slug: "findings-hold-passes-the-cap-on-a-failed"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading the stop check's code for a records change"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_stop.go"
remedy: "For an away session, have the exits through allow hold the findings list to the block cap, counting from the session state read before the stop where it could be read, and show it with a test that fails a hand-back record at the cap with a new finding pending and expects the stop to be let go."
---

A findings hold can pass the stop check's block cap when a hand-back or a stop cannot be recorded. Both failure exits in internal/surface/cli/hook_stop.go answer through the function allow, which gives JudgeFindings an empty verdict, an empty session state and away set to false. The findings list's hold is made there with no count and no check of the cap.

It shows when the cap has just refused that same hold. The ordinary judgement then lets the stop go, with the session to be saved as waiting with a next look, or as stopped. A hand-back is recorded before that save and a stop after it; when either record fails, the session is still saved that way, and allow holds the stop after all. Below the cap, for an away stop outside the conversation window, the saved state already counts the stop, so nothing is lost there.

An exit that reaches allow before the judgement with a findings hold pending, such as the one for an unreadable owed set, holds the stop the same way and adds nothing to the count. The list's own limit of four holds in one chain still applies to all of them. Hand-backs are recorded only under --hold-pushes. Found by reading the code on the default branch, not in a run. iss-2612242131384760, now resolved, was a separate fault on the same failed hand-back: marks left saved for a block that was never made.
