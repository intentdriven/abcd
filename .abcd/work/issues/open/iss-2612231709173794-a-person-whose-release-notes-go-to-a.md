---
schema_version: 1
id: "iss-2612231709173794"
slug: "a-person-whose-release-notes-go-to-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ship.go"
remedy: "First, one line on stderr when a provider has answered: it was sent each record's title and at most 400 characters of its opening, so compare `CHANGELOG.md` and `RELEASE.md` with the records before committing. Add that sentence to `commands/launch.md`. Then withdraw `release notes` from providers in the setup, and have `launch ship` refuse before anything is sent, a stored route included, naming `--route release-changelog-composer=host-decides`. The withdrawal needs a new decision naming Decisions 12 and 14 of itd-2609081951381895; the first step can go ahead without it. The way back is the draft itd-2609301918174237, once a request carries the records. Test, seen failing first: a provider route prints the line; after the withdrawal it exits 2 and the provider receives no request."
---

A person whose release notes go to a provider without a key gets, from `abcd launch ship`, a changelog written by a model that never saw the records, and a line that sounds complete can be wrong. The request holds each record's title and at most 400 characters of its opening (`firstParagraph`, internal/core/changelog/source.go). The composer's prompt says to read the record at its path, and the call has no tools. Calculated over past tags: 10 of 18 issue openings for v0.19.0 and 7 of 19 for v0.19.1 go whole; no resolution is ever sent. The checks do not catch a wrong line. On this route the text cannot be reviewed before the files are written: the practice run needs `--changelog-json`, which the route refuses. The default, the composer on the harness, is not affected. Read in the code; no test was run.
