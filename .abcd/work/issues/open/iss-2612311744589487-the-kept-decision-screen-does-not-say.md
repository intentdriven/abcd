---
schema_version: 1
id: "iss-2612311744589487"
slug: "the-kept-decision-screen-does-not-say"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/decide_gap.go"
remedy: "Add one line to keptSummary saying that only plans naming the decision were checked. Test: the screen carries the line both with and without a plan to rework."
---

The closing screen of a kept decision reads as if every dependence on it had been checked. keptSummary lists the plans whose body still names the decision; with none it says only that the earlier rule is kept. A plan that relies on the decision without naming it, and a build already running, are not looked at. commands/decide.md says the check covers a decision a plan still cites; the screen does not.
