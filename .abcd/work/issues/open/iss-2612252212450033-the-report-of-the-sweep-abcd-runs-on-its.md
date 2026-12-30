---
schema_version: 1
id: "iss-2612252212450033"
slug: "the-report-of-the-sweep-abcd-runs-on-its"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "a closing round on the check for work no status lists, 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/auto.go"
remedy: "Have the report and the page name abcd sweep --json for the rows in full, and change the tests that assert the sentence."
---

The report of the sweep abcd runs on its own says that `abcd sweep` lists every row, and its page says it gives the full list. It prints a summary of counts, and its --show groups print a name and a short word, so a reader sent there for what a cut row left out does not find it. The reasons in full are in `abcd sweep --json`. The text is in internal/core/sweep/auto.go and commands/sweep.md.
