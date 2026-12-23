---
schema_version: 1
id: "iss-2612231500225764"
slug: "a-person-who-added-notes-to-a-memory"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/memory/ingest.go"
remedy: "Replace the delete of the name from `existing` with a refusal in the sibling branch's words: the recorded page has no source block that can be read; mend it or move it away, then ingest again; nothing overwritten. It runs before any write and in the dry run. Do not only remove the delete: the new page would be filed under a second name, the old one would leave the registry, and once mended it would be deleted (iss-2612231442421428). A missing page is still written. Land this with or before iss-2612230848522608, which sends a person with a stale index to this step. Test, failing first: ingest, add a line to the page and break its block, ingest again; the bytes are unchanged and the refusal names the page."
---

A person who added notes to a memory page loses the uncommitted ones when the same source is ingested again with `abcd library ingest` and new pages, if their edit also broke the source block at the top. The run counts as a repair. For a listed page whose block cannot be read, `ingest` (`ingest.go`) takes its name out of the existing pages, so a new page with the same type, domain and slug gets that name and the writer replaces the file. Elsewhere the code keeps such a name taken, or refuses with nothing overwritten. The answer says `repaired` and names the page, not that other text was there; a dry run shows the replace. It is rare. A page whose block still reads is not affected. Read in the code; no test was run. iss-2612231442421428 is a separate fault beside it: a delete of pages that the registry does not list.
