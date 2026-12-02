---
schema_version: 1
id: "iss-2609202058058301"
slug: "a-confirmation-question-must-show-what"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "peer-listing planning interview with the product thinker, 2026-09-20"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/rules.json (GRILL domain); commands/intent.md (planning interview)"
resolution: "The GRILL domain, commands/intent.md and the itd-201 draft say the text a human is asked to accept, edit or strike is quoted in the question itself; the interview's step 3 quotes the press release and step 8 asks one criterion per question with the criterion quoted; abcd rules GRILL renders the rule."
impact: internal
resolved_by:
  commit: "a2488edb1"
---

A confirmation question must show what is being confirmed inside the question itself; the human cannot confirm what they cannot see. During the peer-listing planning interview on 2026-09-20 the agent listed the rewritten acceptance criteria in prose and then asked, through the interactive question tool, "are these thirteen criteria yours as written?", and in reply the product thinker asked which criteria were meant, since they could not see them. The prose an agent writes between tool calls does not reliably reach the human; the question tool is the surface they read. The same shape recurred twice earlier in the session (an explanation of options given in prose, the question asked without it). Ruled by the product thinker: show the options, or the text to be confirmed, before asking for confirmation, in the question itself. Wanted: the GRILL domain in .abcd/rules.json and the interview steps on the intent surface page (step 8, walking every criterion; step 3, confirming the press release) say that the material a human is asked to accept, edit or strike is quoted in the question, never referred to; and the itd-201 draft (every question asked one at a time, in plain language) carries the same rule. Sibling of iss-2609202055103741 (no nonsense options): that one is about which options are offered, this one about the human seeing what they answer.

## Grounds

- pursued: a confirming question carries what it confirms; a question that again asks whether unseen criteria are the human's would show it wrong
