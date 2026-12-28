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

Suppose a dropped checklist item spells a branch one way and a working or waiting item spells it in a different letter case. The stop check then lets the branch go from what is owed. Other parts of abcd treat both spellings as the same branch, and an uncertain case is meant to stay on the owed side
