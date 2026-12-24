---
schema_version: 1
id: "iss-2612230849381165"
slug: "the-implement-page-says-that-a-run-s"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/implement.md"
remedy: "Change the page only. Say that the fingerprint covers the settings in the list, that a drive holds more, and that a run outside a drive does not watch the others, with diff.external, hook.*, aliases and the pagers of single commands as examples. Add no key to watchedConfig, because that would undo the decision. Test: a documentation check that every key the page names as watched is in watchedConfig, and that every key it names as not watched is absent from it."
---

The implement page says that a run's fingerprint covers every repository-level setting that can name a program, and it does not. The list in brackets behind that sentence is right; the word every is not. watchedConfig in configwatch.go leaves out diff.external, hook.*, aliases and the pagers of single commands, and its header says so: a run outside a drive does not watch those. That is a recorded decision (dcn-2611141820167162). The page names diff.external and hook.* only in its part about what a drive holds, and nowhere says that a run without a drive does not watch them. A person who reads only the first sentence expects more than the check does. Found by reading; only the page is wrong. Related record: iss-2610111600058575.
