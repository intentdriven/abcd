---
schema_version: 1
id: "iss-2612230236268866"
slug: "unconfirmed-by-a-run-found-by-reading-in"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "review of the change that counts a killed call's spend"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/supervised_test.go"
remedy: "Give that case a longer limit."
resolution: "Confirmed: with the second launch's shell held back two seconds, its output was missing and the test failed. The two launches say when they have written, and both are launched again under a longer limit, the same for the two, until they have. A longer fixed limit would have cost twice its length on every run and could still be missed."
impact: internal
---

Unconfirmed by a run, found by reading in review: the case "its limit passes" in supervised_test.go gives /bin/sh one second to start and reach echo out. Where one of the two launches does not get there within its limit and the other does, their outputs differ and the test fails.
