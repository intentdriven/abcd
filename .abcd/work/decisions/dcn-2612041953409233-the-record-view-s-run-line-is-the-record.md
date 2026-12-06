---
id: dcn-2612041953409233
slug: the-record-view-s-run-line-is-the-record
date: 2026-12-04
---
2026-12-04 — The record view's Run line is the record's typed NextCommand, built in core/record only from abcd's own verb and a record id that passes the record id pattern, never parsed from the next move's prose, and a held record gets no Run line. Grounds: the security review of cliout-1204 at aad2f49 found that the view lifted the first backticked span of the next move's prose into the Run line, so a held move carrying a span such as a status call chained to a download piped to a shell would be offered as the command to run. To reverse: drop NextCommand and derive the Run line from the move text again, which reopens that finding.
