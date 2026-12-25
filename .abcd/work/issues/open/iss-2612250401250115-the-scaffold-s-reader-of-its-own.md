---
schema_version: 1
id: "iss-2612250401250115"
slug: "the-scaffold-s-reader-of-its-own"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code reading of branches before they landed, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/scaffold/kind.go"
remedy: "Follow calls through the workflows abcd writes, and have the chapter or the report agree on the left-over one. Tests: a gate that calls release.yml leaves it unnamed; the report and the chapter's sentence agree."
---

The scaffold's reader of its own workflows follows direct calls alone, and its text report leaves one workflow out. Where the gate workflow is edited to call release.yml, release.yml is still named as not started, because only the calls of auto-release.yml itself are read. The launch chapter says the report names every workflow of the repository's own, but the text report does not list a left-over release workflow with them, only under its two choices.
