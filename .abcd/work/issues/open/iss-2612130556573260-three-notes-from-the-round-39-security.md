---
schema_version: 1
id: "iss-2612130556573260"
slug: "three-notes-from-the-round-39-security"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "routeflag-1210 reviews"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/labmatrixstore.go"
remedy: "Run at least three rounds before judging; build the replacer once and stop after a few names, and check whether a long guard run fails open in the host hook; and bound the shared cost with an absolute ceiling beside the ratio."
---

Three notes from the round-39 security review of 39b3338 on the guard's timing test and cost. The timing test's round loop can pass a ninefold regression on a loaded runner when one baseline run inflates by half, since it can judge before three rounds; the function arm scans across continuations for each function word and builds a strings.Replacer for each, so a 52 KB line of continued function words costs about ten seconds, as its flat twin already did; and the test's ceiling no longer bounds a blow-up the cd and ls lines share. The ruling that landed round 39 without another round folds them into the first follow-up after this release.
