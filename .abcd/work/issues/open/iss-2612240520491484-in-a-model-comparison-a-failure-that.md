---
schema_version: 1
id: "iss-2612240520491484"
slug: "in-a-model-comparison-a-failure-that"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/handback.go"
remedy: "In `reviewRequests`, return only failures that pass: git that did not answer or start, and a deadline that ran out, marked by one error type. The review then stays undrawn and is drawn again at the end of the run or by a resume. Set a try apart for every other error, and when a resume meets a passing one again, so no try holds up the others for good. Test, seen to fail first: a git that fails once leaves no stored draw; the next draw holds the try."
---

In a model comparison, a failure that would pass can leave a try out of the review for good. abcd calls git in the checkout to put together what the reviewer reads. When git does not answer within two minutes, cannot be started, or the ten minutes for one try run out, the try is set apart with that reason. The draw is stored once. Every later draw reads it back, the review counts as drawn, and a resume finds nothing to do. If this hits every try of a task, none is read. Where a whole review could not be drawn, abcd draws it again. The try keeps its test result, and the report names the try and the reason, but no command has it read afterwards; only a new run does. The draw can run beside other tries, when the computer is busiest. It takes a badly loaded computer, so it is rare. Found by reading the code; it was not run.
