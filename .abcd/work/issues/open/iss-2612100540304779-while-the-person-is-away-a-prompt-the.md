---
schema_version: 1
id: "iss-2612100540304779"
slug: "while-the-person-is-away-a-prompt-the"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/guard_question.go"
remedy: "Make the question guard honour the same person-present window the prompt hook announces, or stop the hook from announcing a window the guard does not honour, with a test that a question inside the window passes the guard."
---

While the person is away, a prompt the hook reads as the person's opens a 15-minute window in which the session is told to put a question to them on the host's question tool rather than routing it, yet the question guard still refuses the tool because the away mode is set, so the session cannot ask the person who is present.
