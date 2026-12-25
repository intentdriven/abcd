---
schema_version: 1
id: "iss-2612240313211189"
slug: "replacing-one-of-two-bundled-intents-by"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/intent/reclassify.go"
remedy: "In `supersede`, when the survivor is also the successor, add the history line to the text already composed for that file, write the file once, and list it once in `written`. Test, seen failing first: plan a bundle of two, supersede one member by the other, and expect in the remaining record both the `supersedes` entry and the line saying the bundle has one member, one entry in `written`, and no record-lint finding. The existing test with a third record stays as it is."
---

Replacing one of two bundled intents by the other leaves a one-way link that record-lint refuses. Two intents form a bundle, and one is retired in favour of the other with `abcd intent reclassify <itd-A> --kind superseded --by <itd-B> --reason "..."`. The verb reports success, but `itd-B` does not get its `supersedes` line. `supersede` composes two new texts for `itd-B` from the same old bytes: one with the `supersedes` line, one with the history line saying the bundle now has one member. It writes them one after the other, so the second erases the first. `itd-A` says `superseded_by: itd-B`, nothing answers it, and record-lint reports a one-way supersession. The next check stops, a second run is refused because the record is already superseded, and only an edit by hand repairs it. `commands/intent.md` says the link is never one-way. A third record as successor works. First release: v0.11.1. Found by reading; nothing was run.
