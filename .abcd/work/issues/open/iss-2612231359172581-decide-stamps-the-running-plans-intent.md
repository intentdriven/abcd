---
schema_version: 1
id: "iss-2612231359172581"
slug: "decide-stamps-the-running-plans-intent"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "planning of itd-2612231258074417"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/decisions"
remedy: "Where the decision's text names an intent, stamp that one; where it names several or another than the run's, say in the output which intent was stamped and take a flag that sets it."
---

abcd decide stamps a decision with the intent of the plan run in progress in the checkout, whatever the decision rules on. Three decisions about itd-2612231258074417 were filed while a plan run for itd-2612231258056955 was open and all three carried the second id, which a reader follows to the wrong plan. They were corrected by hand.
