---
schema_version: 1
id: "iss-2701011407078332"
slug: "relative-cd-timing-test-can-pass-in-one"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrix_walk_test.go"
remedy: "Time the pair through fastestInTurn with the same bound and ceiling; check that a walk made to follow every relative cd fails it even when the first run of the ls line is slowed."
---

TestARelativeCdRepeatedOutsideALoopCostsWhatTheLineDoes can pass on its first round with no untimed run before it (internal/core/guard/labmatrix_walk_test.go:130-139). Where load on the machine slows that first run of the line it compares against, the bound widens, so a walk that follows each relative cd ever deeper could pass. The other ratio tests take an untimed check and at least three rounds before a pass, and the record that closed iss-2612131809122930 says this of the timing-ratio tests as a whole.
