---
schema_version: 1
id: "iss-2612241651026802"
slug: "abcd-guard-check-answers-one-question-at"
severity: "minor"
category: "future-work-seed"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, thirteenth round"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/guard.md"
remedy: "Have `abcd guard check` list on request every refusal of a script with its line and whether it rests on a guess. Comparing a file of lines between two builds, the last release among them, is iss-2612240539326240. A test checks a script holding two refused lines and reads both lines."
refines: [iss-2612240539326240]
---

`abcd guard check` answers one question at a time, so whoever reviews a script or a change to the rules builds the list by hand. For a script it names the line of the first refusal only: on 24 December 2026 a list of every refusal, each with its line and whether it rests on a guess, took 115 checks. For the lines whose verdict a change to the rules alters, see iss-2612240539326240.
