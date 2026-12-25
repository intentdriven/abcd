---
schema_version: 1
id: "iss-2612231646100656"
slug: "a-person-who-will-compare-review-sets"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reviewsheet/sheetread/classify.go"
remedy: "In `ciChecks`, set `CIRead` only when a completed run on one of the lane's own heads is left after the filter; otherwise leave it false and say why in `CIWhy`. Leave `settled()` as it is: the landing has happened, and not keeping an empty answer would ask the forge again on every view. Test, seen failing first: a hand-run lane whose forge lists no run has `CIRead` false and a reason; with one passing pull-request run on its head `CIRead` is true. The two tests in `join_test.go` that expect read need such a run."
---

A person who will compare review sets could be shown a share of missed faults that rests on no check. `ciChecks` (internal/core/reviewsheet/sheetread/classify.go) sets `CIRead` as soon as the forge answers, also when it lists no pull-request run, or none on the lane's own heads. The full check of a hand-run change is always unread, so such a change counts as read with no failure although nothing was checked. Nothing calls the reader yet and the summary is not built, so nobody sees a wrong figure today. It would matter in a repository whose checks run on push only or on an outside service; none was looked for. Two tests expect today's reading. Read in the code; no test was run.
