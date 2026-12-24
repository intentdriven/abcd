---
schema_version: 1
id: "iss-2612222350447575"
slug: "if-abcd-is-killed-outright-while-it"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/spending.go"
remedy: "Filter once in lab.listState: drop only names that begin with .abcd-tmp-, the prefix of abcd's own unfinished writes. Go on refusing every other strange name, because a spending record passed over in silence would leave more of the cap to spend than there is. The one filter covers spending, groups, hand-offs, trials and later readers. Test by planting such a file in each folder and running a launch and a resume, and plant one with another strange name, which must still be refused."
---

If abcd is killed outright while it writes a model matrix run's spending record, that run can never be launched or resumed again. The write leaves a temporary file named .abcd-tmp- and a random part in the record's folder; readSpending (matrix/spending.go) refuses any name it does not know, and readOpenGroups (matrix/groupproof.go) refuses the same file in its folder. Nothing removes the file, and resume exists for exactly this kind of kill. The window is milliseconds, but the effect is permanent. The load record's reader in the same package already skips such names.
