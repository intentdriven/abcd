---
schema_version: 1
id: "iss-2612252022432872"
slug: "while-the-person-is-away-a-session-can"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "friction round 24 of 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/conversation.go"
remedy: "First keep, for each window the prompt hook opens, what it judged by: a digest of the prompt, the number of wake-ups held and whether the host named a source. Then also record a wake-up when the session sets it, so that it does not depend on a later stop check having listed it. Test, seen failing first: a wake-up set and fired with no stop check between opens no window."
---

While the person is away, a session can take a wake-up it set for itself to be the person typing, and for the next 15 minutes it is told to treat them as present and to ask them its questions. Reported from one account on 25 December 2026: from about 18:16 GMT one session saw it six times and another twice on its hourly checks, after earlier wake-ups had been read correctly. Nothing went wrong, because both sessions disregarded the line. The cause was not found and it was not reproduced here. From the code, a wake-up is known only by text that an earlier stop check saw in the list of scheduled prompts, or by a source field that has not been seen in any payload (internal/core/autonomy/conversation.go), and nothing keeps why a window opened, so the next occurrence cannot be explained either.
