---
schema_version: 1
id: "iss-2612311753311605"
slug: "an-answers-file-for-ahoy-install-answers"
severity: "nitpick"
category: "documentation"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/ahoy.md"
remedy: "Refuse an answer whose id no question of the install has, naming the position and not the text, or reword the sentence to say the id is ignored. Test: an answers file with one unknown id is refused with nothing written, or the page's sentence says it is ignored and a test pins that."
---

An answers file for `ahoy install --answers` may name a question that does not exist, and setup says nothing of it. commands/ahoy.md, in the sentence that calls a question's id its key, says an unknown or repeated key is refused. Run on 31 December 2026: an unknown field name was refused, while an unknown answer id was ignored and the run went on to its next question. A mistyped id therefore reads as an answer given.
