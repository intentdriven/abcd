---
schema_version: 1
id: "iss-2612222350421298"
slug: "a-model-matrix-run-can-stop-and-pay-for"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/launch.go"
remedy: "When the secret screen refuses a trial whose reason holds a runner's or a model's words, write the trial again with the reason replaced by abcd's own fixed words, as writeJudgeCall already does for a judge record. Also pass the reason through fsutil.RedactHome in madeTrial so the common case keeps its reason. Test by the outcome: a failed copy keeps its trial whatever its runner or its model wrote, and a resume does not buy it again."
---

A model matrix run can stop and pay for the same copy again because of what a model wrote. When a code copy fails, madeTrial (matrix/launch.go) puts the model's own reason in the copy's trial with the home folder written out. If that reason names a path under the home folder, a user name or an e-mail address, the secret screen refuses the trial, the copy is recorded as interrupted, the launch ends as the run's error and no lane starts another copy. Every copy's clone sits under the home folder, so an absolute path is enough. A resume then treats the copy as cut short and buys it again, although its runner had finished and been paid. The run's spending cap is what ends the repetition.

Added 23 December 2026: any failure of `finish` after the runner answered, a write on a full disk among them, records `interrupted` too, so a resume buys the copy again and removes its clone. Smaller fix: record it `launched`, unscored, and count an answer file with no end record the same way. `report` and the hand-back assume `launched` has a trial. Read in the code; no test was run.
