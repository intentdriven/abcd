---
schema_version: 1
id: "iss-2612160134060530"
slug: "matrix-scores-a-launch-fault-as-the"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "fixing iss-2612160104546713"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/cell.go"
remedy: "Have a runner.Failure say whether the launch or the model failed (refused before a model was called, or ended by the harness on a rejected permission), record such a copy under a trial status of its own that is never scored, name it apart in the report, and say how the copies already scored are read"
resolution: "A runner's failure now says whether something apart from its model refused or ended the launch, and the model matrix records such a copy as not started with its reason, never scored, reviewed or in a rate; copies an earlier run scored read as they were scored."
impact: fix
resolved_by:
  commit: "1cd051c21"
---

The model matrix scores every runner failure inside a cell as the failure of the model, one that the launch caused included. runCopy in internal/core/matrix/cell.go keeps apart only a provider that was down before the copy began; a launch abcd refused before any model was called, and a session opencode ended because a permission question was rejected, both become StatusFailed and count in the pass rate. In run mx-261214150607-063f 20 of 24 local copies were scored so (iss-2612160104546713 removes that cause, not the scoring).

## Grounds

- pursued: every failure inside a cell counted against its model, so a pass rate measured the launch too; widening not_started keeps the rates about the model without a new status
