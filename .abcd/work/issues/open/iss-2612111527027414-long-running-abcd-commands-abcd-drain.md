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
---

Long-running abcd commands (abcd drain --drive, abcd build and the like) do not handle a newer abcd arriving while they run. Today, replacing the file they were started from by an update or a rebuild stops them at their next check. The person wants one of two behaviours: abcd update declines while abcd is in use, or the running command carries on with the version it started on until it is restarted, and notices and says that a newer version is available.
