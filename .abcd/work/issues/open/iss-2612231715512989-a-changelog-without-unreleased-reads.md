---
schema_version: 1
id: "iss-2612231715512989"
slug: "a-changelog-without-unreleased-reads"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/ingest.go"
remedy: "Have the emit step look for the heading with the reader the ingest uses and refuse the cut in the same words, with a test on a tagged repository whose changelog has no heading."
---

In a project that has released before, a `CHANGELOG.md` without the `[Unreleased]` heading reads ready in the preview of a release and is refused only at the ingest, after the prose has been composed. The preview reads the newest dated heading, to see whether a release still waits for its tag (`internal/core/changelog/derive.go`), and in the tree prepared for the next release checks that the file exists (`internal/core/release/emit.go`), but does not look for the `[Unreleased]` heading; the ingest requires it (`internal/core/release/ingest.go`). Found by reading; not run. Any project that adopts abcd with a changelog of its own shape has the same.
