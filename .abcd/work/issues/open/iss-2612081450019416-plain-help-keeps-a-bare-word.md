---
schema_version: 1
id: "iss-2612081450019416"
slug: "plain-help-keeps-a-bare-word"
severity: "minor"
category: "ux"
source: "review-followup"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "per-verb help phrase cut, on branch style-1208"
remedy: "Walk every flag's phrase in a test and refuse a phrase of one bare word."
---

In per-verb plain help, a one-word flag phrase cut before ' (' with no ') ' after it still prints the bare word. The hand-written phrase map catches stale keys, but not a new flag that needs a phrase and has none.

The file the fix touches, as it stands on branch style-1208 (not yet on main): `internal/surface/cli/verbhelp.go`, in `flagPhrase` and its `personFlagPhrases` map, with the test beside it in `internal/surface/cli/verbhelp_test.go`.
