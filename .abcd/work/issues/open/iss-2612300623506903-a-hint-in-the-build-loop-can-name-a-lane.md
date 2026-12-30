---
schema_version: 1
id: "iss-2612300623506903"
slug: "a-hint-in-the-build-loop-can-name-a-lane"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the release-ready branch"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/adopt.go"
remedy: "Every such hint goes through discardCommand with the run's id, a release likewise, and one test reads all hints of the loop package and the held lane's status line in internal/surface/cli/build.go."
---

A hint in the build loop can name a lane without its run. Where a newer run of the same issue has a lane of the same number, following such a line acts on that other run's lane, discarding it or releasing it. The places: internal/core/implement/loop/adopt.go at lines 183, 207, 224, 233 and 247; handback.go at line 347, in both the release and the discard it names; reviewers.go at lines 959 and 1218. The front door has one too: the status line of a held lane, internal/surface/cli/build.go at line 753, names both the release and the discard with the lane alone. All are older than the change that gave a refused discard its run. Read in the code, not run.
