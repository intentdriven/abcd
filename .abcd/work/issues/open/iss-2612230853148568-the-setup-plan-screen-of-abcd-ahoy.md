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

The setup plan screen of abcd ahoy install leaves some of what the value flags ask out of its list. A default that a flag or the answers file answers shows that value, --readme-parts is listed where it names them, and a switch of the PATH entry that --dev asks for has its own line. A flag that changes a saved value on a managed repository is still not a gap, so the plan has no change to list for it; a visibility change shows only through its .gitignore line. When there is also no default and no question only the person can answer, the screen says there is nothing to change; otherwise its counts leave the flag's change out. --live-sessions, --outbound and --attribution get no line either, though the run writes what they ask. This was found by reading; no test was run. It happens on an interactive run with a value flag.
