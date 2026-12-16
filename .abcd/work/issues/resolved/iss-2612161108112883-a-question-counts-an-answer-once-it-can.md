---
schema_version: 1
id: "iss-2612161108112883"
slug: "a-question-counts-an-answer-once-it-can"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "a review of how abcd asks its questions"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ask"
remedy: "Count keys only from when the question is on screen, and choose an approval with the arrow keys or its number."
resolution: "Every question at a terminal counts an answer only once it is on screen and can be read. At a question that approves a change, letters move nothing: the answer is chosen with the arrow keys or its number, the highlight follows the number typed, and Enter takes the highlighted answer."
impact: fix
---

At a terminal, a question counts an answer only once the person can read it, and at a question that approves a change a letter never moves the answer.
