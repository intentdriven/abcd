---
schema_version: 1
id: "iss-2612232323082482"
slug: "two-people-change-abcd-rules-json-the"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/detect.go"
remedy: "`abcd ahoy` loads both files with the loader the hook uses and lists a gap for one that does not load, with the file and the reason, as it does for the other two files. The prompt hook puts one line into its own output, once per session: `abcd's rules are off: <file> does not load; abcd rules shows why`. No partial set is sent. Test: damage each file in turn; the gap and the line appear, and with sound files neither does."
---

Two people change `.abcd/rules.json`, the merge leaves conflict markers, and somebody commits them. From then on no agent in that repository gets abcd's working rules or the team's own. With the machine-wide `rules.json` damaged, that holds for every repository on the computer. Sending nothing is the documented choice. But the prompt hook says so only on standard error, with exit 0 (`internal/surface/cli/cli.go:2265`). Bare `abcd`, `abcd ahoy`, `abcd lint`, `abcd status`, the status line and the session start do not mention it; all were tried with both files. `abcd ahoy` has a line for the same damage in `.abcd/config.json` and `.abcd/guard.json`, while for this file it asks only whether it exists (`internal/core/ahoy/detect.go:418`). `abcd rules` names the file and exits 1, but nobody runs it without a suspicion. The guard keeps refusing what it refused. Since v0.2.0.
