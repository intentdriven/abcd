---
schema_version: 1
id: "iss-2612231240467497"
slug: "abcd-experiment-s-start-screen-lets-a"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/experiment_screens.go"
remedy: "In planRows, where the plan has a cap, make the Cost note read '(estimated; stops at your cap of $C)', and where the estimate is above the cap add a line in the warning colour saying that the run is expected to stop before it is complete. Do not refuse such a plan, since the estimate is a guess. Record the change under 'Changes since the approval' in itd-2612141509467149, as was done for the Check row. Test, failing first: in internal/surface/cli, a plan whose estimate is above its cap draws the warning line."
---

abcd experiment's Start screen lets a person approve a comparison that abcd's own figures say is unlikely to finish. The plan holds both the estimated cost and the spending cap, but the screen shows only the estimate (planRows in experiment_screens.go): no cap, and no warning when the estimate is above it. Planning refuses a paid run with no cap, but never compares the two amounts. Reviews come last, so they are what is likely to be lost. The approved screen in itd-2612141509467149 has no cap row, and commands/experiment.md says that a run stops at the cap; no record weighs an estimate above it. Read in the code; nothing was run. It arrived in the reviewed commits and abcd experiment is in no release yet.
