---
schema_version: 1
id: "iss-2612222330317969"
slug: "the-refusal-that-a-claude-settings-file"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/thinking.go"
remedy: "Name the file with place.shown() in claudeLevelHeld, as claudeOwnSignIn does, and add the thinking-level case to the table in cellenv_test.go that pins the other refusal, so the two walks cannot drift apart again."
---

The refusal that a claude settings file overrides the chosen thinking level prints the account's login name. claudeLevelHeld (thinking.go) names the file with fsutil.RedactHome, which shortens only the home folder, so on a Mac with a device profile the per-person file under the managed-preferences folder is shown with the login name in its path. The sibling refusal in cellkey.go was changed in the same range to write a placeholder there, and this one was added without it.
