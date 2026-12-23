---
schema_version: 1
id: "iss-2612230025156797"
slug: "each-make-precheck-and-each-make"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "evals/harness_test.go"
remedy: "In evals/harness_test.go, keep the result of m.Run, remove the folder, and then exit with that result. The two panics before the tests need nothing, since a panic runs the deferred removal and only os.Exit skips it. This is needed even if iss-2612230009232844 makes the second lane compile only, since that lane still builds."
---

Each make precheck and each make preflight leaves two builds of abcd behind in the computer's temporary folder, 156 MB in all, and nothing removes them. The test harness of the smoke and cold-reading lanes plans to delete its folder when it is done, but it ends with os.Exit, which skips that step. Four such folders were still there a day later.
