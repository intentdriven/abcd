---
schema_version: 1
id: "iss-2612140550549176"
slug: "since-the-gated-precheck"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go"
remedy: "Let a tokenless narrow waiter that has waited longer than one settle take the next gap ahead of the sequence (a fairness turn), or cap a sequence's back-to-back takes before it leaves one settle's gap; extend TestANarrowSequenceLeavesItsHoldUntilItTakes with three takes 10 s apart and a tokenless waiter polling throughout, watched fail first, run through the load gate."
---

Since the gated precheck (iss-2612131723222298, PR #2130) lets one sequence's runs skip the narrow settle and keeps its hold until its next run takes the gate (internal/core/implement/load_wait.go), a sequence whose runs follow each other within 30 seconds holds the account's narrow gate with no gap. A narrow waiter without the token, such as a drive lane's check with a two-minute timeout, can then time out beside four or more such short cycles in a row. The measured precheck's cycles averaged about 100 seconds, so gaps were frequent there, but a precheck of many small packages would not leave them.
