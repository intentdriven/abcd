---
schema_version: 1
id: "iss-2612231845474218"
slug: "from-about-october-2027-and-not-before"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/dates.go"
remedy: "Read the log line by line with `gitutil.EachAsStoredContext` and drop the total limit: `LoadHistory` already works through it one line at a time, so the loop body becomes the callback. Refuse a line that comes back at the full line limit, since that function cuts a longer one without saying so. A failed git run stays an error. iss-2610281402204506 changes the same loop; one change can do both, but this should not wait for it. Test, failing first, with the total limit lowered: a history whose log is larger than it still gives every file its dates. Also: a path line at the line limit is refused by name."
deferred_after: v0.19.1
deferral_reason: "The limit of 64 MiB on the history that the site build reads is reached in about October 2027, and not before June, so nothing stops in this release or in the months after it. The repair reads the history line by line and touches one function. It was found on the evening of the release and is built for the next one."
resolution: "LoadHistory now reads git's log a line at a time through gitutil.EachAsStoredContext, so the size of the log has no limit. A line that reaches 64 KiB refuses the whole read and shows where its path begins. What the walk holds has a second limit of 2 GiB: every path the log names is counted, a deleted one too and a moved one only under its new name, at its length in bytes and 256 more, and past the limit the read is refused. A failed git run is an error and gives no history. The read is as stored, so replace refs, grafts and commit-graph files no longer affect the dates. A parent that a replace ref or a graft hides must therefore be present: where it is missing, git now fails where dates were given before. On this repository every date is the same before and after. Tests in internal/core/site/dates_test.go cover the long log, both limits, the failed run, the replace ref and the hidden missing parent."
impact: fix
resolved_by:
  commit: "2e74601d32a60f8b095140ff7d01ce82ada725ea"
---

From about October 2027, and not before June, nobody working on this repository can land any change: `abcd site build` fails, and with it `make precheck`, `make preflight` and the site-render step of CI on every pull request and queue entry. `LoadHistory` takes the name-status log of the whole history in one answer capped by `maxLogBytes`, 64 MiB. It was 27.8 MB on 23 December and every commit adds to it, so a change with no record is stopped too. After the raw git command the person reads `output exceeded the 67108864-byte cap; the answer would be truncated, and a truncated history is a wrong one`. A project site (`--project`) reads no history and is not affected. The size was measured and the dates calculated; the refusal was read in the code, and no test was run.

## Deferral 2026-12-23

Deferred past v0.19.1: The limit of 64 MiB on the history that the site build reads is reached in about October 2027, and not before June, so nothing stops in this release or in the months after it. The repair reads the history line by line and touches one function. It was found on the evening of the release and is built for the next one.
