---
id: dcn-2612051904351926
slug: the-marketplace-pin-change-lands-tonight
date: 2026-12-05
---
2026-12-05 — The marketplace pin change lands tonight with four notes from its delta review carried to a follow-up: launch pin should also require the release tag's commit to be an ancestor of the checkout's HEAD, so the render is tied to the history the pin change lands on (the release-tags ruleset already forbids moving or deleting a v tag); the gate's previous release is read positionally from CHANGELOG.md and could instead be located by the release being gated; the pin test helper is exported from a non-test file; and rollbackCut keeps a saved-files parameter and a doc comment no production caller uses. None changes a result in the shipped flows, and the cut needs this change's major resolved tonight. Reversed by fixing them on the branch before it lands, at the cost of another pair and preflight.
