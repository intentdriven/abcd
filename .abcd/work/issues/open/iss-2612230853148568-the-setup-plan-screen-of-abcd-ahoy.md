---
schema_version: 1
id: "iss-2612230853148568"
slug: "the-setup-plan-screen-of-abcd-ahoy"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/setup_plan.go"
remedy: "Pass the options to buildSetupPlan: show a flag's value in place of the default, list flag changes to saved values as changes, and treat --readme-parts and --dev the same way. overrideChanges covers saved values only, so on a first setup the shown default itself must be replaced. Test: the plan for a clean repository with --visibility public names that change."
---

The setup plan screen of abcd ahoy install ignores the value flags the person typed. It can list the default for a value a flag has already answered, and Proceed then writes what the flag asked. buildSetupPlan in setup_plan.go takes the detected gaps and the list of questions, never the options. The later steps give the flag precedence over the default. A flag that changes a saved value on a managed repository is not a gap, so the plan has no change to list for it. When there is also no default and no question only the person can answer, the screen says there is nothing to change; otherwise its counts leave the flag's change out. For example, --visibility public on an unmanaged repository is shown as private, then written as public. This was found by reading; no test was run. It happens on an interactive run with a value flag.
