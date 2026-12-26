---
schema_version: 1
id: "iss-2612251631435506"
slug: "a-stage-s-go-starts-telemetry-in-a-home"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "writing the records of 25 December afresh"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive.go"
remedy: "Have abcd write Go's telemetry setting, switched off, into the stage HOME whenever it makes it, at the path Go reads on each system, and keep that file when it empties the home, as it keeps the git configuration; test, failing first, that the go a preflight starts reads mode off"
---

A drive preflight empties its stage home and then runs go there to verify the module cache (runner.ResetStageHome, then runner.VerifyModules, in internal/surface/cli/drain_drive.go). Go starts its telemetry in a home it finds fresh, and the process it starts for that may still be writing under the home while abcd next empties or removes it. A test cannot switch telemetry off in between, so TestAPreflightReadsNoGoWorkspaceOrGoSettingsFile, which runs through this path, is open to the failure that iss-2612251603236011 repaired for go started by tests, and iss-2609092116378524 first recorded. Read in the code, not reproduced. Any project whose drive runs go in the stage home has the same.
