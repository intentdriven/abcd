---
schema_version: 1
id: "iss-2612231646168807"
slug: "a-person-who-chooses-a-model-on-a-green"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_end.go"
remedy: "Carry the kinds of check into `matrix.Findings` and draw one grey line under the rows on the end screen, for example that passed means the declared check passed, so nothing broke and not that the work was delivered, or that the hidden tests passed. Test, seen failing first: the end screen of a run scored by the declared check names it, one scored by hidden tests names those, and a run with both names both."
---

A person who chooses a model on a green 3/3 at the end of `abcd experiment` may take it for work delivered three times, when the repository's own check decided it, which shows only that nothing broke. `matrix.Findings` carries no kind of check, although `ReadFindings` has it, so the end screen (`experiment_end.go`) does not say whether the hidden tests or the declared check stand behind the count. dcn-2612160115343130 says that the summary names which kind it used. Every experiment without hidden tests is open to this. The Start plan shows the declared check before the yes, and `abcd experiment report` says which kind scored. The count itself is not affected. Read in the code; no test was run. In no release.
