---
schema_version: 1
id: "iss-2612310914139707"
slug: "checks-listing-cannot-say-what-a"
severity: "minor"
category: "future-work-seed"
source: "plan-review"
found_during: "review of the draft intent itd-2612310852141162"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/planned/itd-2612310852141162-abcd-checks-lists-every-check-a-project.md"
remedy: "Once checks declare their inputs, have abcd checks list the files and kinds of change that no declared test reads"
related_intents: [itd-2612310852141162, itd-2611241456272313]
---

A listing of checks does not yet say whether a check that starts tests what changed. The first version of abcd checks (itd-2612310852141162) names the files whose change starts no recognised test or vulnerability scan on GitHub, and says what does start for them. A test that starts for a file may still not cover it, and a kind of change that triggers and path filters cannot tell apart is not named. Telling that needs each check's declared inputs (itd-2611241456272313), and no criterion or spec step there promises such a list.
