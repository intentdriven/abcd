---
schema_version: 1
id: "iss-2612240110502120"
slug: "the-refusal-of-a-cut-whose-base-tag"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/guard.go"
remedy: "Say in the refusal what such a repository can do now, in words the release page also carries; a test checks that the step the refusal names is on that page."
---

The refusal of a cut whose base tag holds no surface baseline names a way out that no command page describes. `noBaselineReason` in `internal/core/changelog/guard.go` says that the clean-cutover manual roll is what puts the baseline into a tag. That roll was a one-time step of the plan of 21 July 2026; no command page describes a manual roll, and `commands/launch.md` says not to edit `CHANGELOG.md` or `RELEASE.md` by hand to unblock a release (read). Any project whose newest release tag lacks the baseline would read it.
