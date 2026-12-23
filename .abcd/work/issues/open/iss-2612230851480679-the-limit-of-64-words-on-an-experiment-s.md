---
schema_version: 1
id: "iss-2612230851480679"
slug: "the-limit-of-64-words-on-an-experiment-s"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/declaredcheck_test.go"
remedy: "Make the first word a program that exists, sh, followed by 64 words, and require the refusal to say that at most 64 words are allowed. Test: the case fails when the word count check in commandWords is deleted."
---

The limit of 64 words on an experiment's check command could be removed and no test would fail. The limit works today; only its test is missing. The case for too many words in TestAnExperimentsCheckThatCannotRunIsRefusedByName builds 65 words that are all the letter a. Without the bound in commandWords (declaration.go), checkStarts still refuses the command because no program named a is found, and that refusal also names experiment.check and .abcd/config.json, which is all the test asks. The same function bounds a task's test_command, and no other test reaches the word count. This was found by reading the code.
