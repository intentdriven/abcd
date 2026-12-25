---
schema_version: 1
id: "iss-2612240110513987"
slug: "with-the-visibility-set-to-public-a"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/emit.go"
remedy: "Where the records folder is ignored by git, say so in the refusal, naming the setting and how to change it; a test cuts in such a repository and finds both named."
---

With the visibility set to public, a release cut can say that nothing user-facing shipped without saying why. That setting ignores all of `.abcd/` (`internal/core/ahoy/gitignore.go`), so the records are never committed, and the cut reads records from git (`internal/core/changelog/shipped.go`): it finds none and refuses with `every record in the cut is internal (or the cut is empty)` (`internal/core/release/emit.go`). Read in the code, not reproduced. iss-223 is about the same setting on a repository that commits its record. Any project with public visibility that cuts releases meets it.
