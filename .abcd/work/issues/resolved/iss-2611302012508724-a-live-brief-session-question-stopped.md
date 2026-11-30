---
schema_version: 1
id: "iss-2611302012508724"
slug: "a-live-brief-session-question-stopped"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "surge ledger bundle I review, 2026-11-30"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/setup_interview.go"
remedy: "Let the caller say whether answers already given are kept, and print the kept clause only when they are; a session verb's stop says nothing is recorded. A test stops a session question and a setup question and reads each message."
resolution: "The drawn door now takes a caller's word that the verb keeps none of its answers: every verb that ends on endOnStop marks it so (the live brief session verbs, ahoy remote apply and site setup), and a stop there says nothing is recorded, for the question or the answers before it, while setup's stop still says the earlier answers are kept."
impact: fix
---

A live brief session question stopped with Ctrl-C prints that the answers given before it are kept, but the session verbs record nothing: the message in internal/surface/cli/setup_interview.go's drawn prompter is written for the setup interview, which keeps its answers, and the session verbs ask through the same door.
