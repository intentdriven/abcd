---
schema_version: 1
id: "iss-2612080930497114"
slug: "abcd-land-refuses-a-review-receipt-whose"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "landing records-1208c, 8 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/review.go"
remedy: "The refusal names the accepted line, for example **APPROVE <full sha>** under ### Verdict, and quotes the line it read; optionally accept the at-separated form too, since it carries the same verdict and sha"
resolution: "land's refusal of a verdict line names the accepted form and quotes the line it read, and the at form counts as the same verdict"
impact: fix
resolved_by:
  commit: "b5c15d8b5"
---

abcd land refuses a review receipt whose verdict line is written as the bold verdict followed by at and the sha, saying only that the verdict is not one a validator writes. It does not show the form it accepts (the verdict word and the full sha together inside one bold span), so a reviewer following a slightly different template is refused with nothing to correct by. Met on 8 Dec landing records-1208c.
