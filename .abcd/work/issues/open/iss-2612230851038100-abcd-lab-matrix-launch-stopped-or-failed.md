---
schema_version: 1
id: "iss-2612230851038100"
slug: "abcd-lab-matrix-launch-stopped-or-failed"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/launch.go"
remedy: "In copyLauncher.launch, wrap that error with afterWrite when out.Copies or out.Judges holds anything recorded, or a spending record was written (a judge asked and stopped leaves a hold), and let the message say what was recorded, since a marked error loses the only clause about writes. Test: cancel the launch during the first judge call after copies are made, and assert the message does not say nothing was written and names what was recorded."
---

abcd lab matrix launch, stopped or failed while its runner judges are being asked, says that nothing was written although copies and judge answers were written and paid for. In internal/core/matrix/launch.go, copyLauncher.launch returns the error from the review draw and the judging phase without marking it as written in part. matrixFailure in internal/surface/cli/lab_matrix.go adds the words nothing was written to any error not so marked. It happens on a Ctrl-C or a judge error during the review draw or judging; a stop while copies are being made is reported correctly. The launch table is printed first when it has rows, so the person sees them before the false sentence. Found by reading the code.
