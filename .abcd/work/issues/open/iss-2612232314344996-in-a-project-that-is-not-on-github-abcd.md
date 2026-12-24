---
schema_version: 1
id: "iss-2612232314344996"
slug: "in-a-project-that-is-not-on-github-abcd"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "Warn at the start of `abcd build` and `abcd drain`, before anything is reserved or paid, and in the dry run, when there is no `origin` or `gh` cannot name its repository; ask `gh`, since GitHub Enterprise has other addresses. Do not refuse. Let both refusals name `--discard`. Let `--discard` go on when `gh` says that no remote is on a host it knows; after any other error it refuses as today. State the need in the README and on both command pages. Repair together with iss-2612232218277597. Landing without a pull request is itd-2610261025516272."
deferred_after: v0.19.1
deferral_reason: "Can wait one release: a build has landed only through a GitHub pull request since v0.12.0, the landing is unchanged in this cut, and it was confirmed only while the cut was being tested. No work is lost: the branch stays, and before the push abcd implement step --discard with the lane's name saves the commits in a bundle and ends the lane. It is repaired together with iss-2612232218277597 at the front of the next release, because that repair alone would lead more people to this refusal. The branch savehandback-1223, which changes other parts of the same file, lands before both."
---

In a project that is not on GitHub, `abcd build` and `abcd drain` pay for work they then cannot land. They land only through a pull request opened with `gh`, and neither the start nor the README says so. Without a remote, an implementer and two reviewers finish, then `abcd implement step` refuses: `the repository has no default branch on the remote origin` (`internal/core/implement/loop/land.go:409`). It advises adding a remote. `--discard` with the lane's name ends the lane and keeps its commits in a bundle, but the refusal does not name it. Where `origin` is on another git host, the lane first needs a preflight receipt (iss-2612232218277597). With one, abcd pushes the branch, and every later step ends in gh's error that no remote points to a known GitHub host. So does `--discard`, even after a merge by hand. A drain opens no further issue, and a spec's later steps never start. The branch itself is kept. Since v0.12.0. Seen in small JavaScript repositories with scripted agent answers.

## Deferral 2026-12-23

Deferred past v0.19.1: Can wait one release: a build has landed only through a GitHub pull request since v0.12.0, the landing is unchanged in this cut, and it was confirmed only while the cut was being tested. No work is lost: the branch stays, and before the push abcd implement step --discard with the lane's name saves the commits in a bundle and ends the lane. It is repaired together with iss-2612232218277597 at the front of the next release, because that repair alone would lead more people to this refusal. The branch savehandback-1223, which changes other parts of the same file, lands before both.

Added 24 December 2026: one sentence of the deferral above and of dcn-2612232314390102 is not exact. The file `internal/core/implement/loop/land.go` did change in the release after v0.19.1, in its titles, notes and resolutions. What that release does not change is that a landing needs a GitHub pull request. One more way out does not help either: `abcd implement adopt` refuses a lane whose landing has pushed.
