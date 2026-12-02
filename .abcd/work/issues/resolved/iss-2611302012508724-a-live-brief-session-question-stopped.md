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
resolution: "The drawn door now takes the asking verb's word for what a stop says of the answers given before it. Setup still says they are kept, as its answers record holds them. The live brief session verbs act on no answer until they have them all, so their stop says nothing is recorded, for the question or the answers before it. ahoy remote apply and site setup act on each answer as it is given, so their stop says nothing is recorded or done for the stopped question and the steps before it stay done."
impact: fix
---

A live brief session question stopped with Ctrl-C prints that the answers given before it are kept, but the session verbs record nothing: the message in internal/surface/cli/setup_interview.go's drawn prompter is written for the setup interview, which keeps its answers, and the session verbs ask through the same door.
