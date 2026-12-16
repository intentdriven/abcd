---
schema_version: 1
id: "iss-2612162212260030"
slug: "abcd-decide-reviewed-asks-the-person-to"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "facilitator marking held reversals for itd-2612161234177016"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/decide.md"
remedy: "Ask for a short challenge instead of the whole id (for example the id's last four digits, or a random four-character code shown on screen), drain any typed-ahead input before prompting, and allow several ids in one run with one confirmation each."
---

abcd decide --reviewed asks the person to type back a full 20-character decision id to prove a person is at the keyboard; pasting several review commands at once feeds the later lines in as wrong answers, and retyping long ids is error-prone, so marking four held decisions became a confusing chore on 16 Dec.
