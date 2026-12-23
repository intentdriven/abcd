---
schema_version: 1
id: "iss-2612230851318810"
slug: "a-repeat-of-an-experiment-can-run-with-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_repeat.go"
remedy: "In the same-run branch of settle, when the earlier reviewer is kept and the Reviewer answer no longer names it, set the answer to it again and restore that model's thinking level to the earlier run's, since the other path may have set another. Test: Repeat, then Manual with another reviewer, then Repeat of the same run, and assert the launched reviewer and its level are the earlier ones."
---

A repeat of an experiment can run with a different reviewer from the earlier run while the screen labels it (as before). The two runs' review results then look comparable and are not. In internal/surface/cli/experiment_repeat.go, settle returns early when the same run is chosen again, before it gives the Reviewer step the earlier reviewer back. The step is skipped because the earlier reviewer is kept, so the answer chosen on the Manual path is used. It needs two models that can review, both on the claude runner, and an unusual route: choose Repeat, go back to Manual and pick another reviewer, then go back to Repeat on the same run. The Reviewer row does show the model that will be used. Found by reading the code.
