---
schema_version: 1
id: "iss-2612022218224985"
slug: "a-release-cut-can-wait-at-its-freeze-for"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "release-cut-v0.18.0"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/release/protocol.go"
remedy: "reserve rel-<tag> records the freeze commit (origin's default branch when the reservation is taken) and launch ship cuts from that commit, refusing a later default branch unless --refreeze names why; the cut's timeline names any wait between the set time and the reservation"
resolution: "Fixed by the freeze: abcd reserve rel-<tag> notes origin's default branch as the cut's freeze in the cutting copy's local tier, kept until the reservation is released, and abcd launch ship names it and the time since it and refuses a roll whose base on the default branch is any other commit unless --refreeze <reason> says why (dcn-2612022235359298, dcn-2612022305274369)."
impact: additive
---

A release cut can wait at its freeze for open pull requests: nothing makes the cut take the default branch as it stands at the set time. The v0.18.0 cut set for 01:00 on 2 Dec waited until 04:07 for two docs pull requests, three of its twenty hours, and the only guard against it is a line in a session's runbook.
