---
id: dcn-2612041814302005
slug: one-copy-of-the-abcd-plugin-per-computer
date: 2026-12-04
---
2026-12-04 — One copy of the abcd plugin per computer, at user scope, is the default. The person asked on 4 Dec 2026 whether the project scope earns its place, and suggested it may matter later, when a breaking change lets a team commit to a version. Ruled: ahoy install installs at user scope only; abcd update levels whatever copies exist; ahoy names a project-scope copy as a gap and prints the host command that removes it, never running it. A team that needs a version commits it as a version requirement in .abcd/config.json, which abcd checks at session start and in ahoy, and states when unmet with the update step, rather than as a second plugin copy. Grounds: the host loads the user-scope copy over the project one, so a project copy cannot pin anything today, and a second copy only adds the drift iss-2612041806020876 records. The version requirement is a separate later intent, not part of the sync fix. Reverse by a new decision if the host comes to honour project precedence.
