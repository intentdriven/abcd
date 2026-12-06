---
schema_version: 1
id: "iss-2612041003327856"
slug: "reservations-fill-the-forge-s-branch"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "branch count question, 4 Dec"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core"
remedy: "Keep reservations and hand-backs under a ref namespace of abcd's own outside refs/heads (as forges keep review refs under refs/pull or refs/changes), fetched and pushed explicitly by reserve, peers and sweep, so the branch list shows only work branches; until then, sweep summarises reservations as one count line."
---

Reservations fill the forge's branch list: on 4 December origin held 222 branches, 207 of them abcd-reserved reservation branches, 146 kept only because a hand-back stands on a record still open, so a person asking which branches are needed sees two hundred and finds fifteen. A hand-back is meant to outlive its lane, but nothing bounds how many accumulate or keeps them out of the list people read.
