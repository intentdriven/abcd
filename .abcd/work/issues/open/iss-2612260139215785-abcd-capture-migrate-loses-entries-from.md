---
schema_version: 1
id: "iss-2612260139215785"
slug: "abcd-capture-migrate-loses-entries-from"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "build of reportedin2-1225"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/migrate.go"
remedy: "First a test that fails: migrate a tree where an intent with a one-item-per-line related_issues is due a new id, and assert that no record changes and the report names the file. Then have the migration refuse the whole run, the report included, where a list it has to write goes on below the line of its key."
---

abcd capture migrate loses entries from a related_issues list written one item per line. The migration reads that list from the line of the key alone, so it takes it as empty. Where it then has to write the key (the intent also carries promoted_from, or a record names the intent in promoted_to), it puts a list of the added ids on that line and leaves the old item lines below it, where nothing reads them: the old ids no longer count as related. The report shown before --apply gives the shorter list and says nothing about those lines. A list wrapped onto a second line is cut the same way. abcd capture promote --intent refuses both shapes. Found by reading internal/core/capture/migrate.go and setListField in internal/core/capture/serialize.go; not run.
