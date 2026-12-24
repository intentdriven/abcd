---
schema_version: 1
id: "iss-2612240148553924"
slug: "a-session-that-ends-its-turn-in-another"
severity: "minor"
category: "observation"
source: "impl-review"
found_during: "review of the joined landing after v0.19.2, 24 December"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/sessions.go"
remedy: "Decide first whether one session is to answer for two repositories. If it is, let the stop check also read the record of each repository whose away block this session was given (the prompt hook keeps those marks by repository) and name the repository in the refusal; if not, say on the mode page that the check covers only the repository the session stands in."
---

With the person away, the turn's end is checked for the one repository the session stands in. A session that was given the away rules in one repository and ends its turn in another is judged by the second one's record, so what it left owed in the first is not asked for there. The work is not lost: this session is held for it once it is back there, and the first repository's other sessions once this one has ended. While it runs, they leave out what it holds.
