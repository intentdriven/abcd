---
schema_version: 1
id: "iss-2612231709201384"
slug: "a-person-who-distils-a-web-page-with"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "First, say in `commands/library.md` that abcd reads the source again, and show the word count and title in the text result and dry run, to compare before storing. Then fetch once: without `--pages-json`, keep the fetched text in the local tier, redacted as a kept original is, and print its path and hash, taken with the word count before redaction. With `--pages-json`, use that copy, fetch nothing and refuse a page without its hash, pointing to the file and not printing the hash. Delete the kept text when the pages are stored. Test, seen failing first: with a fetcher whose second answer differs, one fetch is made, and pages without the first hash are refused."
---

A person who distils a web page with `abcd library ingest` can get memory pages stamped with the hash, licence and word count of an unread copy. The host writes the pages from its own reading, before the command starts. abcd then fetches the address a second time, and `pagesJSONDistiller` drops the text and source block that the core passes it. A page that states no source gets abcd's own, so the check that every page cites the source hash compares abcd's value with itself; a page that states another hash is refused. A consent notice, a login page or a change between the two readings gives a different text, and the quotation limits then divide by its word count. A local file needs a wrong path for this. How often the two readings differ was not measured. Since v0.1.0. Read in the code; no test was run.
