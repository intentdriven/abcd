---
schema_version: 1
id: "iss-2612311753501575"
slug: "judge-strike-removes-every-claim-at-its"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "review of the prompts abcd sends its agents, December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/judge.go"
remedy: "Name each finding the judge may strike, and strike by that name rather than by its location; try any new wording against the old with the model that runs the prompt before it replaces it."
---

A strike by the review judge removes every claim made at that file and line, not only the one it ruled false. The strikable set and the strikes are keyed on file and line alone (internal/core/implement/loop/judge.go:196-209 and :363; findings.go:136), so two reviewers' different findings at one line are struck together. No judge runs today: judgeGate (internal/core/implement/loop/reviewset.go:527) refuses every one. iss-2612230003004895 is another way a finding can be struck that the judge did not mean.
