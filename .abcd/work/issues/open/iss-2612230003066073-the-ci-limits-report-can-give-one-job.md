---
schema_version: 1
id: "iss-2612230003066073"
slug: "the-ci-limits-report-can-give-one-job"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/cilimits/limits.go"
remedy: "Accept the bracketed form only for a job that declares a matrix, which readLimits can see in the workflow it has already parsed, and never take in a name that is exactly another declared job's, whether or not that job has a limit. Test with a job named like another plus a bracket, with and without a limit of its own."
---

The CI limits report can give one job another job's time. A job called lint also takes in a separate job called lint (slow), because a name followed by a bracket is read as one leg of a matrix, and the slower of the two is kept. The result can be a false warning. No two jobs in this repository's workflow collide like this, though it does have job names with brackets.
