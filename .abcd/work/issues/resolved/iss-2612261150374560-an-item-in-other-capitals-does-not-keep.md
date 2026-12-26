---
schema_version: 1
id: "iss-2612261150374560"
slug: "an-item-in-other-capitals-does-not-keep"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "settling what the reviews of the drop tips change left"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/autonomy/owedread.go"
remedy: "Match the names that keep a branch owed without regard to capitals"
resolution: "An item in work or waiting now keeps a branch owed however its name is capitalised"
impact: fix
---

The stop check does not keep a branch owed where a working or waiting checklist item names it in other capitals than a dropped item does, although two such spellings count as one branch elsewhere and a doubt counts as owed
