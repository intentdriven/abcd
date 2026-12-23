---
schema_version: 1
id: "iss-2612230851139954"
slug: "a-terminal-interview-can-offer-a-free"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/interview/written.go"
remedy: "Until typed answers are supported, have checkAsk refuse an ask with a non-empty typed field, with a finding that says to offer options, so the role redrafts it and the person never sees it. Test: such an ask is handed back and never drawn."
---

A Terminal interview can offer a free text row and then end when the person uses it, losing what they typed. checkAsk in redraft.go accepts a question with a typed part, and the picker returns the typed words as the answer's value. The loop in written.go then requires the value to be one of the listed options or Later, so it stops before recording the answer. Earlier answers are kept. A run on 23 December confirmed it: the interview ended with an error at the typed answer, the answer before it was kept, and the typed words were not in the record. It is rare: the planning interviewer's page does not list the typed field, but nothing refuses it. Related: dcn-2610040000000008 records that typed answers in these interviews are still to be built.
