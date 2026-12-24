---
schema_version: 1
id: "iss-2612230851360889"
slug: "the-weekly-limit-question-in-abcd-ahoy"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ahoy_connect_limit.go"
remedy: "Have settleLimit return ask.ErrBack for Back and ESC, leaving limitAsked false, so the setup takes the block back and returns to the step before, as at the uses step; Ctrl-C keeps today's behaviour. On the re-run for a connected provider, where no step comes before, label the row as leaving the limit unchanged. Test: Back at the limit question returns to the step before, and the question is put again before the uses."
---

The weekly limit question in abcd ahoy connect has a Back row that says it returns to the step before, but choosing it moves on to the uses step, and ESC does the same. The question is then not asked again in that run, even after going back from the uses step, so the account can end with no limit and be refused until connect is run again. In internal/surface/cli/ahoy_connect_limit.go, settleLimit treats Back and ESC like an interrupt: it marks the question as asked and continues. A code comment says this is meant because the account is already set up, as at the uses step, but at the uses step ESC goes back and takes the block back. The harm is small today: no route enforces a limit yet, and running abcd ahoy connect <name> again asks the question. Found by reading the code. Related: iss-2612130557357397 covers Ctrl-C's exit code at the uses step and end screen, not this.
