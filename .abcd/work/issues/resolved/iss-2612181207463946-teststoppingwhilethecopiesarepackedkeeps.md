---
schema_version: 1
id: "iss-2612181207463946"
slug: "teststoppingwhilethecopiesarepackedkeeps"
severity: "minor"
category: "observation"
source: "agent-finding"
found_during: "nightly CI 18 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_screens_test.go"
remedy: "give the tries their own wait for the reviewer's line, sized for a loaded runner, then wait the usual bound for the packing line"
resolution: "the test waits five times the usual bound for the reviewer's line, then the usual bound for the packing line"
impact: internal
---

TestStoppingWhileTheCopiesArePackedKeepsEveryTry failed the 18 Dec nightly macOS run (shard 2, a loaded runner): one 60s wait covered both tries, the check, both reviews and the packing line, and each try of its slowpack fixture writes 200 MB first, so the tries had not ended when the wait ran out. Not a regression: the test first ran on macOS that night.
