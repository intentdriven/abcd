---
schema_version: 1
id: "iss-2612240520472581"
slug: "abcd-experiment-resume-exits-1-as-for-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_resume.go"
remedy: "Give the error for a cell that cannot run here (`cellReady`) a sentinel, and list it in `refusedResume` beside `ErrPlanChanged`: exit 2, `ExperimentNotStarted`, and words that say nothing was started. Leave every other unknown error a fault with exit 1. Tests, seen to fail first: a resume whose key is gone exits 2, before the plan and after the yes. An unreadable record still exits 1."
---

`abcd experiment resume` exits 1, as for a fault, when a model of the run cannot run here any more, for example because its API key is gone since the run stopped. The answer carries no refusal code and does not say that nothing was started. The page promises exit 2 for a refusal with nothing started, the same for a start and a resume. The start keeps to it: exit 2 and the code `ExperimentNotStarted`. `ExperimentReady` returns an error without a mark of its own, so `refusedResume` takes it for a fault. The question is asked twice, before the plan is shown and after the yes; nothing is written either time, and the cause is printed. A script or an agent reads a plain refusal as a broken run. Found by reading the code; it was not run.
