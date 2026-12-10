---
schema_version: 1
id: "iss-2612091915440760"
slug: "the-dashboard-s-browser-audit-the"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "session notes of 9 Dec, reading #2044's checks"
origin: researcher-authored
production_mode: hand-written
found_at: ".github/workflows/site-screenshots.yml"
remedy: "Once the audit passes on main, add dashboard-audit to the required checks in the main-protection ruleset and its mirror under .abcd/work/rulesets/, or have make precheck run it when a change touches internal/surface/dashboard/ or scripts/dashboard-audit.sh; record the choice against the decision that made the audit optional."
---

The dashboard's browser audit, the dashboard-audit job in site-screenshots.yml and make dashboard-audit that #2044 adds, is run by no check a merge waits on and by neither precheck nor preflight, so a branch that turns it red can still merge, and nothing before the push runs it. On 9 Dec #2044 showed the job red, and the audit alone would have held nothing. The record cannot be worked until #2044 is on main: the job, the script and the make target exist only on that branch.
