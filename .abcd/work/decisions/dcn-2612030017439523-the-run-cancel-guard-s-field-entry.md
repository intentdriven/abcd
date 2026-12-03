---
id: dcn-2612030017439523
slug: the-run-cancel-guard-s-field-entry
date: 2026-12-03
---
2026-12-03 — The run-cancel guard's field entry (gh-api-run-cancel-unread-field) applies only where the line writes no -X or --method, through a new absent_flags pattern field, and reads a field keyed query as a GraphQL query, leaving it to the merge entries; --input and every other field, an unfixed key included, still count. Grounds: gh sends a field as a POST only where no method is written, and the merge rules hold that in auto mode gh api "$EP" -f query=... and -F query=@q.graphql are not blocked, which a refusal of every field broke while naming the run-cancel entry where the merge one is owed. Known gap: a query-keyed field sent to an unfixed path that is a cancel route would cancel a run; a written POST to such a path is still refused (gh-api-run-cancel-unread). Reverse: replace the entry's rest-body-field flag_values with flags [-f|--field|-F|--raw-field|--input] and change the merge test's auto-mode expectation for those two lines. The guard's per-byte work bar rose from 76 to 80 to fit the four run-cancel entries, measured once at 76.0.
