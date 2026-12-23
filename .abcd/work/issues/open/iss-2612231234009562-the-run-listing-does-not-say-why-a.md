---
schema_version: 1
id: "iss-2612231234009562"
slug: "the-run-listing-does-not-say-why-a"
severity: "minor"
category: "ux"
source: "review-followup"
found_during: "loopflake-1223-review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/resume.go"
remedy: "Add a why field to ListedDriver, left out of the JSON when empty, that listRun fills with 'the process table cannot be read' and tableSaid(err) when ListRuns got no table, and print it after the state in internal/surface/cli/implement_resume.go. Regenerate the reference if it lists the field. Test with a stand-in table that fails to read."
---

The listing of a machine's runs shows a run's driver as unknown when the process table could not be read, and does not say so. ListRuns (internal/core/implement/loop/resume.go) drops the read's error, so listRun leaves the state at unknown with no reason, on the screen and in the JSON, and a person cannot tell a machine that failed one read from one that can never make it. Found by reading.
