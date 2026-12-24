---
schema_version: 1
id: "iss-2612231717159995"
slug: "a-person-who-stores-a-web-page-with-abcd"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/memory/ingest.go"
remedy: "Count the visible text only for HTML, XHTML and local .html or .htm files: leave out comments, tags and the contents of script, style, noscript and template, and decode entities. Raise `TokenCountVersion` to 2 and let `MergeIngest` replace an older count. Keep the hash and the licence search on the text as read. Where no visible text is left, store no count. Use the standard library only. The release note says a stored web source can draw a new warning once ingested again. Test, seen failing first: a page served as text/html gets the visible count and version 2, and its hash is unchanged."
---

A person who stores a web page with `abcd library ingest` gets quotation limits that are too loose. `materialFromFetched` passes an HTML body whole through `decodeText`, and `countSourceTokens` counts tags, attribute names, scripts and styles as words of the source. A local .html file is counted the same way. The per-page and cumulative limits divide by that count. Calculated on an invented page, not a real one: a bare page counts 1.2 times its visible words and a usual one 5.0 times, so on the usual one the blocker at 25 per cent never fires. The 150-word limit on one quotation still holds. Read in the code; no test was run. The neighbouring record iss-2612231709201384 covers the second fetch.
