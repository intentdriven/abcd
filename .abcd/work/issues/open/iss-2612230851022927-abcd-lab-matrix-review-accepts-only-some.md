---
schema_version: 1
id: "iss-2612230851022927"
slug: "abcd-lab-matrix-review-accepts-only-some"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/handback.go"
remedy: "Refuse, writing nothing, a set that lacks a host reviewer's answer for a label it was asked about, and name the missing pairs. Add an explicit flag, documented in commands/lab.md, that names a reviewer who will never answer, so a run whose reviewer failed can still record the rest. Test: handing back one of two reviewers' answers is refused; handing back both succeeds; with the flag naming the second reviewer, the first one's answers are recorded."
---

abcd lab matrix review accepts only some of the host reviewers' answers and then closes the task's review record, so the rest can never be recorded. Those copies stay unread in the findings and count as unanswered in the reviewer scores. RecordReviewAnswers in internal/core/matrix/handback.go checks only that at least one answer was given. recordReviews then writes a record that cannot be written again. readReviewAnswers in internal/surface/cli/lab_matrix_copy.go skips files not ending in .json without saying so, and the success line gives the number recorded but not the number asked. It happens when the command is run while a reviewer is still writing, or when an answer is saved under another extension. Found by reading the code. Related: dcn-2611210126151614 covers how a missing verdict is scored, not closing the record.
