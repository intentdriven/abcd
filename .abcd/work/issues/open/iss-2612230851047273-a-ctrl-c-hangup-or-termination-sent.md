---
schema_version: 1
id: "iss-2612230851047273"
slug: "a-ctrl-c-hangup-or-termination-sent"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/lab_matrix_launch.go"
remedy: "Pass the context into SizeRepeats and check it before each hand-off; the next launch resumes a sizing cut short. Have sizingFailure exit 130 on a cancelled context, as bundleFailure does. Do not just release the signals early: that could leave a clone half made. Test: cancel during sizing and assert no further copy is made and the exit is 130."
---

A Ctrl-C, hangup or termination sent while abcd lab matrix launch sizes the repeats is not acted on until the sizing has finished, and a second one is swallowed too. Every extra copy is still cloned and handed off. In internal/surface/cli/lab_matrix_launch.go the signals are caught for the whole command, matrix.SizeRepeats takes no context, and BundleScored checks for the stop only inside its loop over passed or failed trials. Copies are sized only after a pilot with such trials, so a stop during a sizing that made copies ends with exit 130, but late. Only a run with no passed or failed trial exits 0, and there the sizing makes nothing. The sizing window is usually short and spends no money. Found by reading the code.
