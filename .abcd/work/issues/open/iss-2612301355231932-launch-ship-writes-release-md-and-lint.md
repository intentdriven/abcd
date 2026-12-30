---
schema_version: 1
id: "iss-2612301355231932"
slug: "launch-ship-writes-release-md-and-lint"
severity: "minor"
category: "inconsistency"
source: "managed-repo"
found_during: "abcd inbox report rpt-2612301338447176 from a managed repository (root commit 8f29bce2b92a47002d76d5027c020af66d7615ea)"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/defaults/docs-lint.json"
remedy: "One of two: the stray_root_docs rule always accepts the release page that abcd launch ship writes, or launch ship adds RELEASE to the allowlist in .abcd/docs-lint.json. Either way it reaches repositories already set up as well as new ones. Test: cut a first release that ships a user-facing intent, then run abcd lint docs and get no finding for RELEASE.md."
duplicates: [iss-2612232247332535]
---

launch ship writes RELEASE.md and lint docs then refuses it as a stray root file

When a cut ships a user-facing intent, `abcd launch ship` writes `RELEASE.md` at the repository root. `abcd lint docs` then refuses that file under the rule `stray_root_docs`, as a blocker: `top-level markdown 'RELEASE.md' is not in the root allowlist; documentation belongs under docs/`. A file abcd writes should pass abcd's own checks.

Seen in Testimony, a public repository, at v0.5.0, its first release cut with abcd v0.19.3. The practice run and the real cut both succeeded and said nothing about it. It appeared only when the documentation check ran after the release.

Cause: the bundled configuration that `abcd ahoy install` seeds (`internal/core/ahoy/defaults/docs-lint.json`) has no `RELEASE` in its `stray_root_docs` allowlist. How old a repository's configuration is makes no difference: one seeded from that file today refuses the page too. abcd's own `.abcd/docs-lint.json` lists `RELEASE`.

To see it again: in a repository whose allowlist has no `RELEASE` entry, cut a release that ships a user-facing intent, then run `abcd lint docs`.

Workaround used in Testimony: `RELEASE` added by hand to the allowlist in its `.abcd/docs-lint.json`.

iss-2612232247332535, found by code review, already holds this defect, so this record is marked as its duplicate. Its remedy has the rule pass a root `RELEASE.md` that carries the heading the cut writes, which is the first of the two options here, and also adds `RELEASE` to the bundled allowlist. This record adds a sighting in a managed repository and names a second option, having `launch ship` add the entry.

Remedy the reporter proposes: Have launch ship add RELEASE to the stray_root_docs allowlist, or have the rule accept the page that ship writes.

Reported by a managed repository (root commit 8f29bce2b92a47002d76d5027c020af66d7615ea) through the abcd inbox as rpt-2612301338447176, a defect against abcd v0.19.3, surface abcd launch ship.

Evidence:

- rpt-2612301338447176 (the report, kept in the inbox)
- https://github.com/intentdriven/Testimony/pull/92 (the v0.5.0 release change, which carries commit c4fedcf)
- commit c4fedcf in Testimony (the release commit that writes `RELEASE.md`)
- https://github.com/intentdriven/Testimony/pull/93 (merged; adds `RELEASE` to the allowlist)
