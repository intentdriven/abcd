---
schema_version: 1
id: "iss-2611011344205894"
slug: "every-change-that-mints-or-edits-an-adr"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "CI and local compute investigation, 2026-11-01"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/records-only.sh"
remedy: "Match a test's mention of a changed record by its repo-relative path or record id, and by bare file name only when the name is unique in the tree, so a generated index named README.md no longer turns every ADR change into a full gated preflight; keep the fail-closed default for any path a test does name."
---

Every change that mints or edits an ADR takes the full, gated preflight instead of the records-only path, because the ADR index .abcd/development/decisions/adrs/README.md is regenerated with it and scripts/records-only.sh treats a changed path as a test fixture when any test names its bare file name: 'full run: .abcd/development/decisions/adrs/README.md is named by a test (its file name README.md), so it is that test's fixture'. Dozens of files are named README.md and tests naming one of them do not read this one, so a records-only branch with an ADR waits at the load gate (1 to 2 hours on 2026-11-01) and runs the whole Go suite for no test it could affect.

## Note, 24 December 2026, twelfth round

Figures on 24 December: of 10,389 files under the record tiers on the default branch, a test names 525 (301 by file name, 224 by record id). 49 of them are README.md files, and 92 are the two receipts of a release review under `.abcd/work/reviews/`, which tests name by their bare file names, so a records-only change that adds a release's reviews takes the full run.

## Figures 2026-12-25, eighteenth round

Two more cases on 24 December: two branches each took the full run because a test names a file of the same bare name, README.md in one and 03-invariants.md in the other (reported).

## Figures 2026-12-25, twentieth round

More changes of records alone took the full run on 25 December, each because a test names a file it changes. One changed a single link in an ADR. One changed a record that the command line's tests use as sample text. One held 43 records and no code, three of whose files tests or evals name (iss-2612181504252516, adr-2611011231015519 and a `README.md`), and it cost 1 h 09 min of work and 2 h 38 min of waiting (reported). One changed the intake runbook, `.abcd/work/intake.md`. For one of them the log gave neither the form of the run nor the reason for it: the Makefile throws the classifier's reason away when it chooses. Asked for: a records-only run that also runs the tests naming the file, in place of every stage; sample ids in tests that belong to no real record; and the form of the run, with its reason, on the first line of the log.
