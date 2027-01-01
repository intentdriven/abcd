---
schema_version: 1
id: "iss-2701011408508623"
slug: "bare-abcd-line-counted-as-folder-only"
severity: "nitpick"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/ignore_covers.go"
remedy: "Treat the bare .abcd as able to name a file; test first a row in ignore_covers_test.go where git lists a file called .abcd under the line .abcd/ and the line counts as dropped."
---

A line .abcd in .gitignore, with no slash at its end, is counted as covered by a line that ignores folders only. ignoredWhole takes every spelling of the whole-folder line for a folder (internal/core/ahoy/ignore_covers.go:71-76), so .abcd is said to be covered by .abcd/, which does not keep out a plain file of that name. Where a rewrite leaves only the narrower line, such a file shows in git and nothing says so.
