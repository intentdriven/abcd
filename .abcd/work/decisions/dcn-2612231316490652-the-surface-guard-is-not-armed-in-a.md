---
id: dcn-2612231316490652
slug: the-surface-guard-is-not-armed-in-a
date: 2026-12-23
door: two-way
risk: low
reverse: "revert the commit that added the not_armed verdict and the first-release derivation"
files: ["internal/core/changelog/guard.go", "internal/core/changelog/derive.go", "commands/launch.md"]
on_auto: true
---
2026-12-23 — The surface guard is not armed in a repository that keeps no command snapshot, neither at HEAD nor at any release tag: the cut goes on and its report says what was not checked. A repository that never released (no tag of any name, a full clone, a changelog in which no heading names a version and no second-level heading but Unreleased stands) is cut from 0.0.0 over every terminal record, and every open major or critical finding blocks that first cut. Ground: only abcd's own tree writes the snapshot, so elsewhere there was never anything to compare, and no managed project could cut a release. Cost: a managed project's command changes go unchecked, so a break ships under whatever impact its record declares. Reverse by reverting the commit that added the not_armed verdict: the guard then refuses again wherever the snapshot is missing.
