---
schema_version: 1
id: "iss-2612242131384760"
slug: "with-the-person-away-a-stop-block-that-a"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/hook_stop.go"
remedy: "Record the hand-backs before the session state is saved, and save no mark for a block that is not made; a test fails a hand-back under a checklist note and under a question and finds neither marked."
resolution: "The stop hook records the hand-backs before it saves the session state, and a block that a failed hand-back turns into an allow marks neither the owed text, the question nor the checklist set"
impact: fix
---

With the person away, a stop block that a failed hand-back turns into an allow reaches no session, yet two of the marks it saved stand: the checklist set counted as blocked on, so that note is not given again for that set, and the hash of the question blocked, so that message is not blocked again. The marks for the owed text are put back by a second save, which can fail too, leaving the short text standing in for a whole one never given. The stop hook saves the session state before it records the hand-backs.
