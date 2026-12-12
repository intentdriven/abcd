---
schema_version: 1
id: "iss-2612111527027414"
slug: "long-running-abcd-commands-abcd-drain"
severity: "major"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/wall.go"
remedy: "Take the second behaviour: each long-running command runs from a private copy of the binary it started from, so an update or rebuild never stops it. When the installed or dogfood binary differs from the copy, it shows a grey line on its screen and in its log naming the version it runs, the newer one, and the command to restart onto it. abcd update names any long-running commands still on the old version instead of declining. Grounds: refusing the update would leave a multi-day drive blocking every update, while the private copy already planned for iss-2612111459330396 makes carrying on safe."
blocked_by: [iss-2612111459330396]
resolution: "A long-running drive now carries on with the version it started on: it runs from a private read-only copy of that binary, so an update, a relink or a newer dogfood build never stops it. About hourly, after a move, it says once in a grey line on its screen and in its log when the abcd it would start on now differs from its copy, calling it newer only where the dogfood store verified it or its release is later, with the command that starts it again. Each drive records itself under ~/.abcd.noindex/run/drives/ while it runs, and abcd update names every live drive that started from the file it swapped, with its restart command, and refuses nothing. abcd build needs no copy: it starts a run and returns, and each stage is its own short step"
impact: fix
---

Long-running abcd commands (abcd drain --drive, abcd build and the like) do not handle a newer abcd arriving while they run. Today, replacing the file they were started from by an update or a rebuild stops them at their next check. The person wants one of two behaviours: abcd update declines while abcd is in use, or the running command carries on with the version it started on until it is restarted, and notices and says that a newer version is available.
