---
schema_version: 1
id: "iss-2612261711122657"
slug: "sessions-in-one-checkout-overwrite"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "checking what the remedy of iss-2612230851421646 leaves open, 26 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/mode/question.go"
remedy: "Hold the word and the question marker per session under .abcd/.work.local/, keyed by session id (the hook payload's, or CLAUDE_CODE_SESSION_ID for the verbs); a set, the draft check, the question hook and each reset use only the asking session's entry, and an ended session's entry is dropped. Keep the shared mode file, one word as now, for the status line and board: the latest word naming somebody among sessions live or of unknown liveness, else managed. With no session id, act as today and drop every entry. Test: A asks under product-thinker; B sets facilitator, asks an abcd question and a headerless one, and answers; A's draft check still reads product-thinker, the shared word returns to it, and A's answer returns it to managed."
refines: [iss-2612230851421646]
---

Sessions sharing a checkout can take the waiting state and the open-question marker from each other

One checkout holds one `mode` file, one `question_open` marker and one `question_open_session` file under `.abcd/.work.local/`. With two sessions in it, there are three ways for one to disturb the other:

- `abcd mode <state>` run in the second session replaces the word the first one set. When the two words differ it also removes the first one's marker (`ClearQuestionOpenOtherThan` in `internal/core/mode/question.go`).
- An abcd question admitted in the second session, or refused while the mode names somebody, writes the marker and the session file over the first one's (`MarkQuestionOpen`). A chip in the older form also replaces the word.
- Another tool's question in the second session does the same overwrite when the mode names somebody (`markUncheckedOpen` in `internal/surface/cli/guard_question.go`).

After either of the last two, an answer or a message in the second session resets the mode while the first still waits. The draft check (`abcd guard question` and the question hook) reads the same shared word, so a draft can also be checked for the wrong person.

The remedy of iss-2612230851421646 does not reach these. It compares against the session named in the session file, which by then names the second session, and it leaves a plain set alone.

Found by reading the code. Not reproduced.
