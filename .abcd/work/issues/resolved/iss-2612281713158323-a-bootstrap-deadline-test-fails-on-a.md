---
schema_version: 1
id: "iss-2612281713158323"
slug: "a-bootstrap-deadline-test-fails-on-a"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a full test run on 28 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/bootstrap_slowline_test.go"
remedy: "Keep the upper bound of the deadline less the reserve, and take the lower bound from the time the run really took, measured around the script, in place of the fixed 3 seconds"
resolution: "The download limit's lower bound now follows the time the run really took, measured around the script, in place of the fixed 3 seconds; the upper bound is unchanged. Seen to pass with the version fetch slowed by 5 seconds, where the fixed bound failed."
impact: internal
---

A bootstrap test can fail on a loaded computer although nothing is wrong. TestBootstrapDeadlineIsCheckedBeforeCurl (internal/surface/cli/bootstrap_slowline_test.go) lets the download's limit be at most 3 seconds under the deadline less the reserve, and hooks/bootstrap.sh takes from the limit every second that passed since it started. On 28 December 2026, about 17:00 UTC, a full run of an unrelated branch, one that touches neither the test nor the script, failed only there: in the case with a deadline of 200 the test expected 134 and curl was handed 130, while the computer's load average was above 700 through another project's work (reported). The cost was a second full run. What the test has to show, that every fetch is limited within the deadline and that the reserve is kept, does not depend on how many seconds passed before the download began.
