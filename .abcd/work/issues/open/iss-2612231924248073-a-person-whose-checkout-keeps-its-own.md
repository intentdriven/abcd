---
schema_version: 1
id: "iss-2612231924248073"
slug: "a-person-whose-checkout-keeps-its-own"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/location.go"
remedy: "1. In an undeclared checkout whose own transcripts folder holds records, staged or quarantined files, `history`, `history list`, `history staged` and session start print the count and how to list the path, never that every session is stored. Not through `Resolve`'s notes: the drain would repeat it at every prompt. 2. `SurveyBacklog` also reads each declared path; a missing one is not found, never gone, as a drive may be unmounted. Count only, and never move or drain them unasked: a line may have been removed on purpose. Tests, failing first: a renamed checkout; `--all-repos` counting a declared one."
---

A person whose checkout keeps its own transcripts (listed in `~/.abcd.noindex/local-transcript-roots`) loses sight of them once it is moved or its line is removed. `abcd history list` shows none, and `history staged` can say every ended session is stored while some are still waiting in the checkout. `Resolve` matches the exact path. `SurveyBacklog`, behind `history staged --all-repos` and the session-start report, reads the user-level store alone, so declared checkouts are never counted: a code comment says so, no page does. Listing the present path brings them back, as the folder moves with the checkout, but nothing says so. The folder and its rights do not change. First releases: v0.8.0 (the declaration), v0.9.0 (the survey). Seen in a throwaway home; no test was run.
