---
schema_version: 1
id: "iss-2612112201353923"
slug: "the-guard-s-home-file-prefilter-reads"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "security review of needs step 2 (run-2612111509175903)"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/facilitatorstore.go"
remedy: "Run the prefilter over the dequoted tokens the path reader already uses, or drop it and let pathUses decide, with fixtures for a quote-split home folder name writing each guarded store."
---

The guard's home-file prefilter reads the raw command text: facilitatorStoreSignal on the default branch (homeFileSignal as needs step 2 extends it) returns before any path is resolved unless the line holds the home folder's name contiguously or a glob character, so a line that splits the name with quotes, such as ~/.abc'd'.noindex followed by a write of config.json, reaches the facilitator store unseen, though the tokenizer would dequote it to the guarded path. The needs step 2 change extends the same prefilter to needs.json. Variables building the name are a named residual of adr-42; quoting is not, since the parser already dequotes words.

## Two test rows are left, added 2026-12-23

The code half is done: since a78c19ef24 the guard drops the quotes before it looks for the name, and 0d53bb2178 removed the early check of the raw text. Judged as text with a build of 20 December 2026, a write to config.json or needs.json through a name split by single or double quotes, and a copy onto config.json, are refused, and a read is still allowed. TestQuotedAndGlobSpellingsOfTheHomeFolderAreRead in internal/core/guard/spendstore_test.go already has such rows for writes to config.json and to the spending ledger. A write to needs.json and a copy onto config.json have none. Add those two rows and close this record. Both pass at once, because the code half is done; to see them fail, run them on the parent of a78c19ef24.
