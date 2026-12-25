---
schema_version: 1
id: "iss-2612240449363994"
slug: "a-recall-word-in-cyrillic-greek-japanese"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules/rules.go"
remedy: "In `termHit`, match a word of plain letters and digits as today. Look for any other word in the lower-cased prompt, both composed (NFC): between word borders in Latin, Greek and Cyrillic, anywhere in other scripts. Do not widen the shared cut: `mergeして` would become one word and stop recalling `merge`. Tests, seen failing first: `платёж` is found, so is `결제` in `결제를`, and `été` does not match `don't`. `merge` is still found in `mergeして`, and every present matcher test stays."
---

A recall word in Cyrillic, Greek, Japanese or Korean letters never brings anything back. `abcd memory add --recall` and a domain in `.abcd/rules.json` take it without a remark. `termHit` (line 908 of `internal/core/rules/rules.go`) cuts word and prompt to a to z and 0 to 9, and answers no when nothing of the word is left. The check that refuses a word no prompt could match (`checkRecall` in `internal/core/memnote/schema.go`) accepts a letter of any script. The pages say that a note comes back when a prompt matches one of its words. The note is kept, `abcd memory list` shows it, and a plain English word beside the others makes it work. A short accented word has the opposite fault: `été` is cut to `t` and matches every prompt with `don't`. Longer German and French words work. Read in the code, and tried on a copy of the cut. Rule domains since v0.2.0, notes since v0.14.2.
