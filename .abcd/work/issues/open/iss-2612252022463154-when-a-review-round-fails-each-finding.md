---
schema_version: 1
id: "iss-2612252022463154"
slug: "when-a-review-round-fails-each-finding"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "friction round 24 of 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "agents/ruthless-reviewer.md"
remedy: "Have both reviewer pages ask, where a finding is an input a check missed, what the check does with input it does not know, and report that answer as the finding. From a second failed round, have the reader say, after listing its own findings, which earlier stopping finding each one shares a cause with, pointing to it by round and place and never by a label; land --record-round keeps the link and, where there is one, says to change how the check works instead of adding the missed input, without refusing. Test, seen failing first: a second round that links a finding to an earlier one prints that line, and one that links none prints nothing."
---

When a review round fails, each finding is repaired by itself and nothing asks what the findings share, so one cause can stop a branch several times. In one case the first failed round already held several findings with one cause, which lay in what a check did with input it did not know. The repairs were handed on input by input, and later rounds found more of the same, until the way the check worked was changed. Asking at the first stop what the check does with input it does not recognise would have shown it. Any project with a check on what it is given can meet this.
