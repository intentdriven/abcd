---
schema_version: 1
id: "iss-2612231104032771"
slug: "a-narrow-run-that-is-not-narrow-waits-as"
severity: "minor"
category: "process"
source: "impl-review"
found_during: "review of a combined landing"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "With --wait --narrow, refuse such a command at once with exit 2, naming why it is not narrow and the form that is, since dropping --narrow is how a caller asks for a whole run; check first whether a caller such as precheck-audits relies on the fallback."
---

A run asked for with --narrow that does not count as narrow says so once and then waits as a whole run. A shell script, a race run or four or more packages is such a run: abcd implement load --wait --narrow prints in its first line that the command is not a narrow run, so --narrow marks nothing, and waits. An agent that starts it in the background reads the last line of the log, so nobody sees the notice. On 23 December 2026 five runs of three sessions waited up to an hour each, and past its turn such a run makes every narrow run stand aside for up to five minutes.
