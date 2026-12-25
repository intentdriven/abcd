---
schema_version: 1
id: "iss-2612250401221425"
slug: "the-release-protocol-text-says-that"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code reading of branches before they landed, 24 and 25 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/protocol.go"
remedy: "Say that the auto-release workflow tags the merged commit and makes the release page. A test reads both forms of the text and finds no claim that merging publishes."
refines: [iss-2612232243292255]
---

The release protocol text says that merging publishes the release, where merging makes the tag and the release page. Two sentences in internal/core/release/protocol.go say it; a project with its own publish workflow can read them as saying the package goes out, which such a workflow may never do (iss-2612232247305980).
