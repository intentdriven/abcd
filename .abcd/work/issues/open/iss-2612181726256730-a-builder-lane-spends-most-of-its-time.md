---
schema_version: 1
id: "iss-2612181726256730"
slug: "a-builder-lane-spends-most-of-its-time"
severity: "minor"
category: "observation"
source: "review-followup"
found_during: "gemrev-1218 builder, seven prechecks, 18 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "the builder brief and the build loop's stage order"
remedy: "Have the build loop and every builder brief run the narrow gates (make precheck-gates and the changed packages through the load gate) after each fix, hold the whole precheck until the review pair has passed, and run it once; fold this into the fix-round intent itd-2612181618027464 when it is planned."
---

A builder lane spends most of its time in repeated whole prechecks: the one-shot provider reviewer (gemrev-1218) ran seven between 14:50 and 17:30 on 18 December. Three failed on gates a narrow run finds in a minute (the reach audit on exported helpers, the command page's sentence and worked example, the file-delimiter audit), two followed review rounds whose fixes each needed a fresh whole precheck, and one stopped on the disk floor. The order is the cost: the builder runs the whole precheck before review, so every review round forces another.
