---
id: itd-2612131024461127
slug: when-a-maintainer-cuts-a-release-abcd
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
related_issues: [iss-2610141938299842, iss-282, iss-2608271804188295]
related_intents: [itd-2609151658486398]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
supersedes: [itd-70]
---

# A release cut retires superseded releases and keeps their tags

## Press Release

> When a maintainer cuts a release, abcd retires the releases it supersedes by deleting each whole Release, never a single asset and never its tag, so the source of every version stays buildable while only the versions the repository supports stay on offer. It acts only after the new release is verified and every live pin, the plugin catalogue first, points at it, and it leaves the previous release in place for a short grace period so a bad cut has something to roll back to. Before 1.0 abcd's own repository offers the newest release alone. After 1.0 the last release of each major line stays on offer for a stated support window, inside which security fixes are backported, and is withdrawn or marked unsupported when the window ends. In any other repository abcd manages, retention is off until the maintainer turns it on, at any version, and until then the cut shows what a prune would remove.

## Why This Matters

A maintainer who cuts releases often today deletes superseded Releases by hand at every cut (iss-2610141938299842), or leaves old binaries on offer long after they stop being supported. Three records already pull in different directions: itd-70 keeps one release per minor line, its own later research argues for keeping every release, and itd-108, the curated plugin-artifact intent, leaves open whether immutable releases retire the prune altogether. This intent supersedes itd-70, answers itd-108's open question (whole-Release deletion works under immutability), and states one rule built on the ideate verdict of 2026-12-13 (dcn-2612131024392849): retention decides what a repository offers, deletion is of whole Releases only, tags always stay, and a managed repository is never pruned unless its maintainer asks for it.

## Mechanism

We expect this to hold because the forge already separates the two things the rule keeps apart: deleting a Release leaves its tag unless the tag is asked for, and immutable releases forbid deleting single assets but not whole Releases, so a whole-Release prune works whether or not a repository turns immutability on. Go toolchains from 1.21 rebuild byte-identically with the same toolchain, CGO off and `-trimpath` (whether a linker version stamp reproduces is not established), and the module proxy keeps source on a best-effort basis, so a kept tag is a real source of the version even when its binary is gone. The claim is falsified if a supported user flow (a named-tag update, the plugin catalogue, a generated container blueprint, a published advisory's patched versions) needs a deleted binary and cannot be redirected.

## Scope Conditions

- abcd's own repository, released as Go binaries attached to GitHub Releases.
- Managed repositories only where the maintainer has turned retention on; their default is a preview.
- Before 1.0, a breaking change is signalled by a minor bump (adr-37); after 1.0, by a major bump.

## Acceptance Criteria

- Given abcd's own repository before 1.0 and a cut that publishes and verifies a new release, when the catalogue pin has moved to it and the grace period has passed, then every older Release is deleted whole, every tag stays, and the cut reports each Release it removed.
- Given a cut whose new release is not yet verified, or whose catalogue pin still names an older release, when retention would run, then nothing is deleted and the cut says why.
- Given a repository with immutable releases turned on, when retention runs, then it deletes whole Releases and never attempts to delete a single asset.
- Given a managed repository that has not turned retention on, when it cuts a release, then nothing is deleted and the cut shows what a prune would remove.
- Given a repository past 1.0 with a declared support window, when a cut runs, then the last release of each major line inside its window stays on offer, a line whose window has ended is withdrawn or marked unsupported, and the rule is recorded in one ADR that supersedes the launch brief's newest-per-line rule.
- Given a new release that is verified and pinned, when the grace period has not yet passed, then the previous Release is still on offer, and once it has passed the release workflow, not a person, deletes it and reports that it did.
- Given a managed repository that has turned retention on, when it cuts a release, then the same rule runs as in abcd's own repository and the cut reports each Release it removed.
- Given a user who runs the update command for a tag whose Release was retired, when the command runs, then it refuses with a message naming the tag and how to rebuild it from source, not a checksum failure.

## Open Questions

- A container blueprint abcd generates writes a download URL pinned to the release current when it was written, into the user's own repository, where no catalogue repoint reaches it: does the blueprint move to the newest release at each cut, build from the tag, or refuse with a rebuild-from-source message once its release is retired?
- Published security advisories carry `patched_versions` that name specific releases (itd-2609151658486398): once such a release is retired, does the advisory keep naming it as a floor, or name the newest release on offer?
- Should the intent carry a verified rebuild recipe (pinned toolchain, flags, expected digest) so a rebuilt binary can be compared against its surviving attestation?

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
