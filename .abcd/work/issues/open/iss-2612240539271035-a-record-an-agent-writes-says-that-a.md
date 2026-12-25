---
schema_version: 1
id: "iss-2612240539271035"
slug: "a-record-an-agent-writes-says-that-a"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eighth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "In an agent's session, which the record writers already tell by its marker variables, default `--source` to `agent-finding`, and leave existing records alone. A test captures with a marker set and reads `agent-finding`, and without one reads `user-observation`. Change `commands/capture.md` in the same step: when the words are the person's, the agent passes `--source user-observation`. A test reads that line on the page."
---

A record an agent writes says that a user saw the fault. `abcd capture` without `--source` writes `user-observation`, also when an agent's session calls it (`internal/surface/cli/cli.go`). Among this repository's resolved records 949 carry that value (counted), and nothing tells how many of them a user saw. Any project where agents capture records has the same.
