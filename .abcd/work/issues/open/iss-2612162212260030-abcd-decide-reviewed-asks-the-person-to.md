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
remedy: "Now: ask for a short challenge (the id's last four digits or a shown code), drain typed-ahead input, and take several ids in one run. Later, as part of the move to the web and app surfaces, the product thinker ruled that person-only acts (review marks, held one-way decisions, every act refused to an agent) be redesigned there: shown plainly to the product thinker and technical facilitator with what each changes, and confirmed by a proof of the person an agent cannot produce, such as a device passkey or platform authenticator prompt, so the step is transparent for people and impossible for agents to game."
---

abcd decide --reviewed asks the person to type back a full 20-character decision id to prove a person is at the keyboard; pasting several review commands at once feeds the later lines in as wrong answers, and retyping long ids is error-prone, so marking four held decisions became a confusing chore on 16 Dec.
