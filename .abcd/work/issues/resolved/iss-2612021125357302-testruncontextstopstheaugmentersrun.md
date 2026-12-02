---
schema_version: 1
id: "iss-2612021125357302"
slug: "testruncontextstopstheaugmentersrun"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/scanner/augment_context_test.go"
remedy: "Cancel the run context once the augmenter has started (a channel the augmenter closes on entry), not on a 100ms timer, so the test proves the context is handed over whatever the runner's speed; the principle a test asserts behaviour, never a duration, is iss-2609012020476120's, and testing/synctest is the alternative it names"
resolution: "TestRunContextStopsTheAugmentersRun now cancels the run context once the augmenter has started, not on a 100ms timer, so it holds on a slow runner; TestARunContextEndedBeforeTheRunSkipsTheAugmenter covers the path the timer used to fall into: a context already ended starts no run and degrades the scanner"
impact: internal
---

TestRunContextStopsTheAugmentersRun failed on the macOS release suite of v0.18.0 (release run 46863809645, shard 1): the augmenter's run was not handed the run context, after 0.26s. The test gives the run context a 100ms timeout before it builds the scanner; on a loaded runner under the race detector building the scanner takes longer, so the context has ended before ScanText runs, the scanner rightly skips the augmenter (augment.go: the time ran out before it was run), and the test's assertion that the augmenter saw the stop fails. The test asserts a race against the wall clock, not the behaviour.
