---
schema_version: 1
id: "iss-2612311110198167"
slug: "stub-hint-command-silent-without-folder"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "review of the ignore-line change, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/banlist_scaffold.go:820"
remedy: "The hint should lead the reader to the deciding line whether or not the folder is on disk, with a test that follows the hint in a repository where the folder is absent and expects that line."
---

The hint for a missing private banned-names stub, shown where git does not ignore the store, gives a git check-ignore command on the folder .abcd/.work.local that is to name the line which decides. Where that folder is not on disk (a fresh clone, or a line added by hand before any setup run was allowed to create it) and the line that brings it back ends in a slash, git matches the line against no folder: the command prints nothing and ends with status 1, so the reader finds no cause. Nothing is exposed, since there is no file yet; an approved setup run creates the folder, after which the command answers.
