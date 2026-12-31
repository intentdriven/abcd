---
schema_version: 1
id: "iss-2612312259133624"
slug: "embark-from-does-not-repeat-the-count-of"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "review of the findings repairs"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/embark.go"
remedy: "Print the probe's line on reviewed decisions in the result of embark from too"
---

embark from does not repeat the count of incoming decisions that arrive marked as reviewed: the probe prints it, and someone who skips the probe is not told
