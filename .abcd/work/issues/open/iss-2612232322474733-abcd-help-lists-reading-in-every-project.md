---
schema_version: 1
id: "iss-2612232322474733"
slug: "abcd-help-lists-reading-in-every-project"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reading/scope.go"
remedy: "Look first whether the preset file exists. If it does not, say in one sentence that this project has no reading presets and that readings at present need abcd's own full record, and stop. Let the bare verb say the same instead of naming a charter that is not there, and add the sentence to `commands/reading.md` and the `explain` text. Whether readings should work in other projects is a question for an intent."
---

`abcd --help` lists `reading` in every project. In a freshly set up one, `abcd reading assemble` is refused at all four positions. Three say that `.abcd/config/reading-presets.json` `is not tracked`, although there is no such file, so a person looks for something to `git add` (`internal/core/reading/scope.go:424`). Neither `commands/reading.md` nor `abcd explain` shows what the file holds. Copying abcd's own does not help: the next refusals ask for `.abcd/record-lint.json`, then for a folder of intents, then for `.abcd/development/brief/01-product`, a chapter of abcd's own brief that the program expects by name. Bare `abcd reading` points to a charter that is not there. Nothing is lost, but an agent can spend a long time on one refusal after the other. The preset check is there since v0.7.0. Seen with the widening position; the others were tried only as far as the first refusal.
