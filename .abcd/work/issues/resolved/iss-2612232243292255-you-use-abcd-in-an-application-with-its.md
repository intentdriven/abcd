---
schema_version: 1
id: "iss-2612232243292255"
slug: "you-use-abcd-in-an-application-with-its"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/protocol.go"
remedy: "In `ReceiptsProtocolFor`, also look for `auto-release.yml`. Where it is present, say that merging tags and publishes. Where it is absent and the project has its own `release.yml` or `release.yaml`, say to tag the merged commit with the new version, the way the project does, and push the tag; do not promise what its workflow does. Otherwise keep today's sentence. Use the same answer in the practice run, and name the tag to push in the `release-in-flight` refusal. Test all three cases with a scaffolded application."
deferred_after: v0.19.1
deferral_reason: "Can wait one release: nothing is lost and nothing is published that the person did not ask for. Pushing the tag by hand completes the release, and the next cut then runs; this was tried. The wrong text is in the releases since v0.11.1, but a cut in a project that is not a plugin was refused until v0.19.1, so this cut is the first after which a person can act on it, and its pull request says so. It was confirmed only while the cut was being tested. It is repaired in the next release."
resolution: "launch ship, its practice run and the release-in-flight refusal now say what tags a merged version in your repository: auto-release.yml where you have it, and otherwise you, with the tag to push; where that workflow holds versions back and is not yet on the default branch, they say to merge it first"
impact: fix
resolved_by:
  commit: "e7dbd5a949"
---

You use abcd in an application with its own `.github/workflows/release.yml`. `abcd launch scaffold` leaves that file alone and, as designed, writes no `auto-release.yml`. `abcd launch ship` still ends with: merge, and `the auto-release workflow tags the merged commit` (`internal/core/release/protocol.go:57`). The practice run says the same. After the merge nothing is tagged, and the next cut is refused as `in flight - tag pending` without naming a step. The runbook the scaffold wrote does say to tag the merged commit yourself; neither message points to it. In a project without a release workflow the opposite is wrong: after a complete scaffold the last step says that nothing tags or publishes the cut (line 50), while merging does both. The texts read `release.yml` alone, and these kinds of project get other files. The texts are wrong since v0.11.1. Until v0.19.1 the cut itself was refused in such projects, so the release after it is the first where it matters. Seen in a Rust and an npm project, with the forge simulated. Nothing is lost: pushing the tag by hand completes the release.

## Deferral 2026-12-23

Deferred past v0.19.1: Can wait one release: nothing is lost and nothing is published that the person did not ask for. Pushing the tag by hand completes the release, and the next cut then runs; this was tried. The wrong text is in the releases since v0.11.1, but a cut in a project that is not a plugin was refused until v0.19.1, so this cut is the first after which a person can act on it, and its pull request says so. It was confirmed only while the cut was being tested. It is repaired in the next release.

Added 24 December 2026, from a comparison of all the open records with each other: Finding `auto-release.yml` in the checkout is not enough. If it is not yet on the default branch, say to merge the workflow first and cut afterwards: a version heading that arrives together with the workflow is not released (iss-2612231314241501). Say that merging makes the tag and the release page, not that it publishes; a publish workflow of the project's own is not started (iss-2612232247305980). Test a cut made on the scaffold's own branch.

Added 24 December 2026: Read whether `auto-release.yml` is on the default branch as last fetched. If it is not, or that cannot be read, add that a version merged together with the workflow is not released, so the workflow lands first. In the refusal name a tag only for such a version or a project's own release workflow; otherwise say to wait for auto-release.
