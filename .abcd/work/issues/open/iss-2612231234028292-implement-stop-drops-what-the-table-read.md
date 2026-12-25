---
schema_version: 1
id: "iss-2612231234028292"
slug: "implement-stop-drops-what-the-table-read"
severity: "minor"
category: "ux"
source: "review-followup"
found_during: "loopflake-1223-review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_stop.go"
remedy: "Make the fixed sentence end, at both returns, with '; the read of the process table failed with: ' and the error, through fsutil.RedactHome and termsafe.Sanitize as tableSaid does in internal/core/implement/loop/control.go. What the command decides stays the same. Test each of the two reads failing."
---

abcd implement stop drops what a failed read of the process table said. hostSessionLook (internal/surface/cli/implement_stop.go) reads the table to find an agent session above the command, twice where the first walk has a gap, and answers both failures with one fixed sentence that blames a machine too loaded to run it. On a machine that can never make the read, running it again does not help, and nothing says what to mend. Found by reading. In the loop package, the refusals that rest on this read name the cause already.
