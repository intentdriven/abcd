---
schema_version: 1
id: "iss-2612230848522608"
slug: "when-the-memory-index-or-the"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/memory/bare.go"
remedy: "Name abcd library ingest <path-or-https-url> and say that ingesting any source already held rebuilds the file. Keep the placeholder inside the code span so that libraryDrift shows it. Test: take the command named in each drift warning and check that the command tree accepts its arguments."
---

When the memory index or the contradictions register is stale, abcd library tells the person to run abcd library ingest, and that command as written is refused. Both warnings in bare.go name the command with no argument, but the ingest command (cli.go) requires exactly one path or https address. Ingesting a source already held does rebuild both files, but the message does not say what to give or that such a source will do. It happens when the files drift from the pages, for example after two branches that each ingested a source are merged, or after a page is edited by hand. It was read in the code and not run. Related record: iss-2609091647582259.
