---
schema_version: 1
id: "iss-2612311118021501"
slug: "narrow-block-note-asks-needless-delete"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the ignore-line change, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/apply.go:1353"
remedy: "The note should drop its step of deleting a line by hand and ask only to add the full line and run setup; a test should follow the note in a repository whose .gitignore has a line of the person after the block."
---

The note after a narrowed public block tells the reader to add the line /.abcd/ to the block, then to delete by hand each line .abcd/.work.local/ from that block and from above it, then to run setup again. The deletion is not needed: a block that holds the full line is no longer read as narrow, so adding that line and running setup is enough.
