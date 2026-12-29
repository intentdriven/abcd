---
schema_version: 1
id: "iss-2612241924273857"
slug: "decision-records-take-appended-lines"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "review of decision records, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/24-decide.md"
remedy: "record-lint refuses any change to a decision record already on the default branch other than the review mark and the removal of a line appended after the record was written, with a test for the mark and one for an appended line; the same change takes the appended lines out, which restores each record as it was written, and where the newer decision does not already name the one it refines, a new decision record states the link."
---

Decision records take lines appended after they were written, and no record gate refuses it.

The decide chapter (.abcd/development/brief/04-surfaces/24-decide.md, under Recording a decision) says a decision record's line is never edited, that a correction is a new record, and that the one edit a record takes after it is written is the review mark. Eleven decision records on main carry a `Refined by`, `Superseded by`, `Corrected by` or `Narrowed by` line added by a commit later than the one that added the record: dcn-2611201515517724, dcn-2611201533566242, dcn-2611201543068670, dcn-2611201553101150, dcn-2611291107520618, dcn-2612092232363190, dcn-2612092244512456, dcn-2612092245173359, dcn-2612092345391183, dcn-2612092345551373 and dcn-2612100148107321. Five records, one of those among them, also carry an `Extended by` line added later: dcn-2612092232374585, dcn-2612092345259291, dcn-2612100147531442, dcn-2612100148107321 and dcn-2612100240097712.

The record gates pass such a change. The decision rules of record-lint (internal/core/lint/schema.go) judge a record's frontmatter, its filename and the date its body opens with, and no gate in the Makefile compares a decision record with its copy on the default branch.
