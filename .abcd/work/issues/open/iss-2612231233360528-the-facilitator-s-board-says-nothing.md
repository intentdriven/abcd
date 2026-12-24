---
schema_version: 1
id: "iss-2612231233360528"
slug: "the-facilitator-s-board-says-nothing"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/board_summary.go"
remedy: "Keep the findings owed line, and add a private findings line when that count is above zero, both with abcd capture owed beneath. Add an unreadable count to boardFindingsLine, left out of --json when zero, include it in the check for an empty list, draw it as the warning Some findings not read, and add it to findingsRow. Private text stays off the board. Test, failing first: beside TestFacilitatorBoardWaitingLines, a list of private entries alone draws a line, and a list of one refused file alone draws the warning."
---

The facilitator's board says nothing about private findings, which only the person can settle, nor about findings abcd could not read, so the person can think nothing is owed. facilitatorSummary draws the findings line only when the open count is above zero, although the brief says the line shows when the list holds any entry. boardFindings never looks at View.Unreadable, so a list whose only entries are refused files gives no line in any form, nothing in --json and nothing on stderr. For private findings, the text form (--format text) and --json still give the count, and abcd capture owed names both kinds. A private entry holds no session's stop and the session-start notice leaves it out, so little else prompts the person. Read in the code, no test run. Older than the reviewed commits.
