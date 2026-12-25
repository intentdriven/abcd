---
schema_version: 1
id: "iss-2612232016416553"
slug: "abcd-guard-check-cannot-judge-a-command"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026, fourth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/guard.go"
remedy: "Give `guard check` a flag that judges the line as an unattended session's call, through the same function the hook uses, with a test that the two agree on a here-document holding a backtick."
---

`abcd guard check` cannot judge a command line as the guard would where nobody is attending, so an agent learns of that refusal only by running the line. Its help offers `--command` and `--json` and nothing else. Run on 23 December 2026 at ff89c8445a: asked about a here-document whose text holds a backtick and appends to a note, it answered `allow`, while the same evening a line of that shape was reported refused in a session nobody attends, where the hook holds it (`host-held-shape`). Any project with the guard on has the same.
