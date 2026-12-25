---
schema_version: 1
id: "iss-2612232322504970"
slug: "for-each-prompt-abcd-reads-at-most-256"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/memory/recallpages.go"
remedy: "Keep the limits. Let `library ingest`, bare `library` and `library lint` warn when a store is over one of them, with the first page left out and the number of pages concerned. Drop `recalling nothing from it` where only the rest is left out, in the hook and in `rules --prompt`. Name both limits in `docs/explanation/memory.md`. Test with one page over the limit."
---

For each prompt abcd reads at most 256 memory pages, or 1 MiB, of a store, in the order of their file names (`internal/core/memory/recallpages.go:119`). Pages after that point are never recalled, however well they match. `abcd library ingest` still says `ingested`, and `abcd library` and `abcd library lint` say nothing. A page whose name begins with `fact_` is left out before any that begins with `concept_`, so the page added last may be one that never comes. Only the hook's stderr and `abcd rules --prompt` mention it, and both contradict themselves: pages from a named one on are not recalled, and then nothing is recalled from the store, although the pages before are. The documentation does not name the limits. Since v0.16.0. Seen with 258 small pages.
