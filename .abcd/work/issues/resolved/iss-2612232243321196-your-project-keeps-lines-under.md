---
schema_version: 1
id: "iss-2612232243321196"
slug: "your-project-keeps-lines-under"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/ingest.go"
remedy: "Change the advice in the refusal: take the lines out, make the cut, and put them under the new version's heading in the same commit; do not give them a dated heading of their own, because finished work would then be listed in no changelog. The refusal itself stays: a derived section takes in no text written by hand. Test: the refusal names the way out and no longer advises a dated heading."
resolution: "The refusal of a changelog with lines under Unreleased now says to take the lines out, make the cut and put them under the new version's heading in the same commit, and not to give them a dated heading."
impact: internal
resolved_by:
  commit: "abf6317a388cf0b23ebd39c6f34c01f822fd0d44"
---

Your project keeps lines under `## [Unreleased]` in `CHANGELOG.md`, the usual form. `abcd launch ship` refuses to write its section there (`internal/core/release/ingest.go:955`) and advises you to roll the existing entries into a dated heading by hand. If you do that and merge, the heading becomes a release of its own, with the old lines alone: a version number and a tag are spent. Every issue and intent finished before that tag counts as part of it, so no later changelog lists them, and nothing says so. In a small npm project, with the forge simulated, a finished feature and a fix appeared in no changelog. The records themselves stay. The sentence is old, but until v0.19.1 the cut was refused earlier in every project other than abcd's own, so no released version leads such a project to it; the cut after v0.19.1 is the first that would. What works, tried twice: take the lines out, cut the release, and put them under the new heading in the same commit.

## Grounds

- pursued: we expect that nobody spends a version on hand-kept lines any more; a project whose finished work is missing from its changelog after a first cut would show us wrong
