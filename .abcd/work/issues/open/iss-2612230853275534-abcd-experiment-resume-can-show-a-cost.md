---
schema_version: 1
id: "iss-2612230853275534"
slug: "abcd-experiment-resume-can-show-a-cost"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/experiment/resume.go"
remedy: "Count the runner reviewer jobs judgeJobs returns, per cell, into a field of their own in Progress, running it whenever any task is drawn. Price them in estimateLeft beside Unreviewed, and add a Reviews row to the resume plan, so the readings left are named even with no price set. Test: end a fixture run with every reading not started, and assert that the resume's cost is the reviewer's price times the copies."
---

abcd experiment resume can show a cost of about $0.00, or one too low, and then buy reviewer readings the figure left out. The person says yes to a number that is not what is left. estimateLeft in internal/core/experiment/resume.go prices reviewer cells over Unreviewed, the tries whose task review is not yet drawn. A drawn review with unanswered readings is still asked on resume (judgeJobs in internal/core/matrix), at no shown price. It happens when a reading could not start when it came due, because the reviewer's key, account credit, provider or harness failed, and the run is resumed once that works again; such a reading was counted as nothing spent. A stop in the short gap between two readings also reaches it. An ordinary Ctrl-C during a reading does not: all the reading held counts as spent and the resume is refused, and a rate limit the runner recognises does the same. With several tasks, those still undrawn are priced, so the figure is too low and not zero. The same screen shows the cap left, and spending does not pass it by more than the response that crosses it. Found by reading the code.

Added 24 December 2026, from a comparison of all the open records with each other: The sentence that an ordinary Ctrl-C does not lead here is out of date: since iss-2612231240445936, a killed reading with a price is counted at no more than five times that price, and the run can be resumed. The resume price can then leave out readings still to come. Test: stop a run during the first of several readings; the price covers the rest.
