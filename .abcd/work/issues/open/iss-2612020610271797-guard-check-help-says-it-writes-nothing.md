---
schema_version: 1
id: "iss-2612020610271797"
slug: "guard-check-help-says-it-writes-nothing"
severity: "nitpick"
category: "documentation"
source: "drift-detection"
found_during: "v0.18.0 release docs-currency review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/surface/sentences.go"
remedy: "Reword the guard check sentence in internal/core/surface/sentences.go to name the fetch a merge line makes, then regenerate the command facts and the CLI reference."
---

The one-line help of abcd guard check says it writes nothing, but for a command line holding a merge command it fetches origin's default branch, which adds objects and can move the remote-tracking branch, as commands/guard.md now says.
