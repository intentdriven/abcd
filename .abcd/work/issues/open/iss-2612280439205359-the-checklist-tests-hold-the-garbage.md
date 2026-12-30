---
schema_version: 1
id: "iss-2612280439205359"
slug: "the-checklist-tests-hold-the-garbage"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "v0.19.3 release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/checklist/collections_test.go"
remedy: "Move go.mod to a Go release that has the fix (backport golang/go 83798, on the Go 1.27.6 milestone), then delete internal/core/checklist/collections_test.go and its calls."
---

The checklist tests hold the garbage collector off around the writes they stop by a panic and the held scans they end with runtime.Goexit, to keep clear of a Go runtime crash (golang/go 82394); once a Go release with the fix is out, that arrangement is dead weight and go.mod still names a release without the fix.

Two of those callers, each around a write stopped by a panic: internal/core/checklist/untold_test.go (TestASessionStartsMoveStoppedStillNamesTheVersion, from line 142) and internal/core/checklist/way_back_test.go (TestAMoveTakesTheOldListOnlyAsItWasJudged, from line 165). Both hold the collector off already, and both go with the arrangement.
