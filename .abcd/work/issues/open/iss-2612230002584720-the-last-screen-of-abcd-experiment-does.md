---
schema_version: 1
id: "iss-2612230002584720"
slug: "the-last-screen-of-abcd-experiment-does"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_screens.go"
remedy: "In planRows and resumeRows always draw a Check row with the note that it runs each try's code as you, not in a sandbox. For items with hidden tests the row reads hidden tests, as the intent has it, with one row for each distinct folder and command; when only some items have them, say which items each row checks. Add screen tests for a repeat where every item has hidden tests and one where some do."
---

The last screen of abcd experiment does not say what will check the tries when a repeated run had hidden tests. The command's help says that screen shows the command that checks each one. When every item has hidden tests there is no Check row and no note that the tests run outside a sandbox; when only some have them, the row names a command that does not check those items. The resume screen has the same gap. The person did approve the same folder and command earlier, in abcd lab matrix, and nobody else can put one there.

Added 24 December 2026: Keep the words `first on the frozen commit, up to 30 min` on the row of the repository's own check only: a task's hidden tests are not run there first (dcn-2612231231276096). Show every row and never shorten the list, since the yes is to all of it.
