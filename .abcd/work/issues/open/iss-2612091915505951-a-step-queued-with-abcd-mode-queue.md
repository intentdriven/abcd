---
schema_version: 1
id: "iss-2612091915505951"
slug: "a-step-queued-with-abcd-mode-queue"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "session notes of 9 Dec, a queued step asked again after it was ruled"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/mode_away.go"
remedy: "Add abcd mode queue --settle <n> --by <dcn-N or commit>, which marks the step settled and keeps the reference beside it, and have a session read origin's decisions for a queued step's subject before it puts that step to the person."
refines: [iss-2612051626034331]
---

A step queued with abcd mode queue cannot be withdrawn or marked settled once a decision or a commit answers it: the step stays listed, and a later session reads it and puts the same question to the person again. On 9 Dec steps already ruled on origin were still listed and were asked again. iss-2612051626034331 asks for done and overtaken in an interactive walk of the queue; this asks for a settle that names what settled it, and for a session to check before it asks.

## Half of this is built, added 2026-12-23

abcd mode queue --settle <handle> --by <reference> came with 63cdb78bb2 and d6c1bc9d91. It names a step by its handle and not by its number, as dcn-2612201925414700 rules. What is left is the second half: before a session puts a queued step to the person, it reads the decisions on origin about that step's subject.
