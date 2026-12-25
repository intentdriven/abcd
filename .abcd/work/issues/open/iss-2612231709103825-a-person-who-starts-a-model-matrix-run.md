---
schema_version: 1
id: "iss-2612231709103825"
slug: "a-person-who-starts-a-model-matrix-run"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/lab_matrix.go"
remedy: "Count them as refused without naming a cause, and print each kept reason under its copy, passed through `fsutil.RedactHome` first and escaped as `renderHandOff` does. Where all refused copies of a task share one reason, print it once for the task. Correct the comment on `HandOffRefused`. No refusal changes. Test, seen failing first: with a hidden test also committed, the text holds the hidden-test reason, no home path and no mention of the secret scan; a copy the scan refuses still names the scan through its reason."
---

A person who starts a model matrix run with `abcd lab matrix` can be sent to look for a secret that is not there: every refused copy is counted as `refused by the secret scan`. A copy is refused for other reasons too, among them a hidden test already in the frozen commit, and a scan or folder that could not be read. `handOffAgain` gives them all one state, `startedView` (lab_matrix.go) words that state as the scan's, and `renderStarted` prints the key, state and clone but not the kept reason. A rerun prints the same. `--json` carries the reason. A copy on the host or on a local model is never scanned. A hidden test in the commit refuses every copy of its task, and nothing is launched for a refused copy. Read in the code; no test was run.
