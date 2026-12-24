---
schema_version: 1
id: "iss-2612232152054457"
slug: "abcd-library-ingest-records-the-current"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/memory/ingest.go"
remedy: "In `ingest.go`, pass `unknown` as the year, as for the author, and let `buildCitation` accept a word or a number. Do not guess a year. Say `YYYY` or `unknown` in `09-provenance-substrate.md`. Entries already stored keep their year, and the JSON field can then hold a word. Test, failing today: ingest a file with the clock in 2027; the result, the page and the registry all say `unknown`."
---

`abcd library ingest` records the current year as the year of every source it stores. An article from 2011 stored today gets 2026. The author, which abcd does not know either, is given as `unknown`. The wrong year stands in the command's result, in the memory page and in the sources registry, and `abcd library ask` repeats it. A page that brings its own source block keeps its own year, but the result and the registry are still wrong. The day of the ingest is stored separately and is right. No other part of abcd uses the year. Since v0.1.0. Seen in a throwaway repository.
