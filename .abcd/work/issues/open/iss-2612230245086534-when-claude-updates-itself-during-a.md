---
schema_version: 1
id: "iss-2612230245086534"
slug: "when-claude-updates-itself-during-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Give wall.go one helper that shows the file's name as it is when it has the form of a version and cleans it otherwise. Use it in the four places (the signature that changed while it was read, the login refusal, the file that went away, and the signing check) and in onHarnessFile. Leave safeWord alone. dcn-2612071746340960 left its other callers as they are, so record in the same change a decision that amends it for these four. Test each of the four places with a path that ends in a version."
---

When claude updates itself during a drive, messages from four places in core/runner/wall.go can call its file an error. The file is named after its version, such as 2.1.338, and the function that cleans names for display (safeWord) turns any name with a dot into the words an error. A person can then read that an error is not verified as signed by the signing team and be told to look at that install. iss-2612071554233459 fixed the same fault in one message (onHarnessFile), and dcn-2612071746340960 left the function's other callers as they were without naming these. They appear only when the new file's signature, login or proof fails or has to wait.
