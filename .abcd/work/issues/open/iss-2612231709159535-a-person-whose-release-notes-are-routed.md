---
schema_version: 1
id: "iss-2612231709159535"
slug: "a-person-whose-release-notes-are-routed"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ship.go"
remedy: "Judge the freeze and run the pre-flight in front of the send, so that a refusal costs no call. After the answer, read again what can have moved meanwhile: HEAD, the freeze, the uncommitted paths, the release in flight and the macOS result. Without that second reading a change made during the wait would pass. Keeping a refused answer can follow, shared with iss-2612231458440121: the next run must then take it itself, since `--changelog-json` is refused on a provider route. Test, seen failing first, with the fake provider: a cut off its freeze, and one with an uncommitted payload file, each exit 2 with no call."
---

A person whose release notes are routed to a provider without a key waits, and may pay, for a composed changelog that `abcd launch ship` then drops. The verb sends the cut, and only afterwards, inside `runShipIngest`, judges the freeze and, where the repository publishes a plugin archive, the pre-flight gates and uncommitted files. None of these reads the answer. The answer is held in memory only, so a refusal loses it and prints no receipt, and the next run sends again. It needs the person's own routing; where it applies, the causes of refusal are ordinary, such as a later merge on the default branch or an uncommitted payload file. A cut that is not ready is never sent, and a composer run by the host is not affected. Read in the code; no test was run and no provider called.

Added 24 December 2026, from a comparison of all the open records with each other: Look at iss-2612231709173794 before building. Its second step, which needs a decision, withdraws release notes from providers and refuses before anything is sent. If that is taken first, the fault here can no longer happen and this record can be closed without moving any check. If it is not taken, build as written; that record's first step does not change this one.
