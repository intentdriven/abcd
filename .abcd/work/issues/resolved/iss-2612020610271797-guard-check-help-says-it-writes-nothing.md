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
resolution: "guard check's sentence now says it writes only a fetch from origin for a merge, the fetch of origin's default branch it makes to read facilitator.mode for a line holding a merge command, within its siblings' length (157 characters against guard's 158); the command facts and the CLI reference are regenerated"
impact: fix
---

The one-line help of abcd guard check says it writes nothing, but for a command line holding a merge command it fetches origin's default branch, which adds objects and can move the remote-tracking branch, as commands/guard.md now says.
