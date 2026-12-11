---
schema_version: 1
id: "iss-2612071743154964"
slug: "abcd-implement-outage-abcd-implement"
severity: "minor"
category: "drift"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/testdata/terminal-writers-pending.txt"
remedy: "draw each through the summary frame (or wholeField) and delete its line from testdata/terminal-writers-pending.txt"
resolution: "The four writers draw through the summary frame and left the pending list"
impact: fix
resolved_by:
  commit: "f2ec818bd"
---

abcd implement outage, abcd implement step --run and --discard, and abcd mode queue are named by the drain move and mode summaries but print through writers not held to the summary's promise, so they sit in the pending list of the summary audit
