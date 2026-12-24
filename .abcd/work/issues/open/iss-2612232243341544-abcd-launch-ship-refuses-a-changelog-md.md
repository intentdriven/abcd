---
schema_version: 1
id: "iss-2612232243341544"
slug: "abcd-launch-ship-refuses-a-changelog-md"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/emit.go"
remedy: "Make the same check in the preview and in the first step of `abcd launch ship`, before any text is written, with a refusal code of its own that `abcd explain` knows and the command page lists, and the same way out as the last step gives. In the runbook, name `abcd launch ship` as the way to make the dated section. Test: a finished record and one line under `[Unreleased]` are refused at both places."
---

`abcd launch ship` refuses a `CHANGELOG.md` with lines under `## [Unreleased]` only at its last step. The preview (`abcd launch --dry-run`) says that its checks passed, the first step of the ship says ready, an agent composes the release text, and only then the ingest refuses (`internal/core/release/ingest.go:955`). `abcd lint` says nothing either. A project that keeps its changelog by hand meets this at its first cut, and again whenever somebody adds a line by hand, and pays for the composing each time. The runbook that `abcd launch scaffold` writes makes it likelier: its first paragraph and its first step still describe a release as rolling the section into a dated heading by hand, and do not name `abcd launch ship`. Done that way, finished records are listed in no changelog. Seen in a small npm project with the forge simulated.
