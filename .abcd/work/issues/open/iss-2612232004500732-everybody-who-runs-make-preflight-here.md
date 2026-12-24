---
schema_version: 1
id: "iss-2612232004500732"
slug: "everybody-who-runs-make-preflight-here"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/heldlane.go"
remedy: "In `internal/testreuse/survey.go`, for a package whose only use of `testing` is `testing.Testing()`, ignore `os.Getwd` and keep every other mark. Add a ceiling test on always-run tests per package over the real tree. Do not take a package for product code merely because no function takes a testing value: that drops gitutil's `--show-toplevel` and `--git-common-dir` marks and fails `TestAHelperPackageCountsAsWhatTheTestReaches`. Test: a test calls, with an absolute folder, an `os.Getwd` user in a package importing `testing` for `testing.Testing()` alone; it must be reusable, and is not today."
---

Everybody who runs `make preflight` here will wait about two minutes longer on a run that could reuse its results. Since 18 December the race stage runs about 800 more tests again every time, about 700 s of package time (calculated from log medians). `internal/testreuse` takes `internal/gitutil` for a test helper because it imports `testing`, only for `testing.Testing()`; `physicalDir`, reached before every git start, calls `os.Getwd`, which marks a test as reading the checkout. Tests run every time went from 2,257 to 3,097 between two logs that morning, 83 of them new (reading 28 to 224, landing 38 to 264). No release holds it. The cli package's tests hid the wait until their split (iss-2612230009226782), which is in v0.19.2; since then it should show. That was not measured. Read in code and logs.
