---
schema_version: 1
id: "iss-2612041806020876"
slug: "copies-of-abcd-on-one-computer-drift"
severity: "major"
category: "ux"
source: "user-observation"
found_during: "[redacted-user] session, 4 Dec 2026, after a plugin update in the host"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/update.go"
remedy: "Build itd-2611251834407931 now and widen it per the person's ruling: abcd update, ahoy and the session-start hook list every copy (plugin at user and project scope, the binary on the command path) with the one answering; abcd update levels every copy it can to one release in the same act, running the host's own plugin update command for each scope that differs once the person has said yes to the update, and verifying afterwards; the session-start line tells the person when the copy answering is older than another installed copy, with the one command that levels them. Grounds: the host records each scope's copy in installed_plugins.json and offers a scoped plugin update command, so leveling needs no inference."
resolution: "Every copy of abcd on the computer is listed by ahoy, the version line, the board and update; the session start tells the person when the copy answering is older; abcd update levels each plugin copy with the host's own scoped command after the person's yes and reads the record again"
impact: additive
resolved_by:
  intent: "itd-2611251834407931"
  spec: "spc-2612041813091955"
  commit: "c3ca54c2b"
---

Copies of abcd on one computer drift apart and nothing keeps them level. On 4 Dec 2026 the person updated the plugin in a session, the host moved the project-scope copy to 0.18.1 and left the user-scope copy at 0.17.1, which every session in the project goes on loading; the binary on the command path was already 0.18.1. The same split was recorded on 24 Oct, 21 Nov and 25 Nov (iss-2611251739422396, iss-2611251742484774), and the drafts that would report it (itd-2611251834407931) and check for a release (itd-2611252040542374) have not been built. The person ruled that every copy of abcd must always be in sync, and that this is a major problem.
