---
schema_version: 1
id: "iss-2612231442421428"
slug: "abcd-library-ingest-and-abcd-library-ask"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/memory/writer.go"
remedy: "Leave the page and name it. `pruneOrphans` only returns the unlisted names, worked out after the registry is written. Report them as `unlisted`, not `pruned`, and print each in the text of `ingest` and `ask --file-back`, through `termsafe.Sanitize`. The registry need not learn the new name. Remove the unused code in `plan.go`, correct `09-provenance-substrate.md` and the comments, and have `commands/library.md` report the names. Land this before or together with the fix of iss-2612230848522608, which tells a person with a stale index, as after a rename, to ingest any source already held, and so into this delete. Test, failing first: rename a page, add a line, ingest another source, and its bytes are unchanged; likewise a copy; re-ingest the same source and each named page exists; both texts name it."
---

`abcd library ingest`, and `abcd library ask --file-back` when it writes, delete a memory page that a person renamed or copied by hand, with any text added. Before each write `pruneOrphans` (`writer.go`) removes every page citing a source in the sources registry when no such entry lists its file name: after a rename, a copy, or a merge that kept one side's entry for a source both hold. No copy is kept. The text output says nothing; only `--json` and the dry run name the page. Ingesting the same source after a rename, with the same type, domain, slug and first line, can print `repaired` and name the file just deleted. A page edited under its own name, or citing no registered source, is spared here, but not by a repair if its source block is damaged (recorded separately). Git restores committed text; uncommitted text is lost, and where git ignores `.abcd/` the whole page is. So since v0.1.0. A rename by hand is not frequent. Two simultaneous first ingests can also, very rarely, unlist a page. Read in the code; no test was run. Related: iss-2609012037432966.
