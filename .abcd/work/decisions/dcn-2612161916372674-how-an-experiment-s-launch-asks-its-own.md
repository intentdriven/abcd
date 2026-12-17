---
id: dcn-2612161916372674
slug: how-an-experiment-s-launch-asks-its-own
date: 2026-12-16
door: two-way
risk: high
reverse: "Make reviewLane.in send a task as soon as its own tries are in, and pass unasked false to reviewRequests from drawReview in internal/core/matrix/reviews.go."
files: ["internal/core/matrix/reviews.go", "internal/core/matrix/handback.go"]
on_auto: true
---
2026-12-16 — How an experiment's launch asks its own reviews (spc-2612160118357936 step 14). A task's review is drawn and asked once its last try is in, beside the other tasks' tries, but no reading starts while a metered try of the run is still to be made. A copy no request can be made for, or whose request the secret screen refuses, is kept apart with its reason and the rest are asked, where a draw by hand is refused whole. No copy is seeded, so an experiment measures no recall on seeded defects. A copy whose score never came does not hold up its task's draw. A review that cannot be drawn is named and is not the run's error. Grounds: a reviewer on claude reports its cost at its end and so holds all that is left of the cap while it reads (dcn-2612161632265257), so a builder beside it would wait or be ended for it; nobody is at an experiment to act on a refusal or to hand a copy back; and the plan the person says yes to prices one reading of each try.
