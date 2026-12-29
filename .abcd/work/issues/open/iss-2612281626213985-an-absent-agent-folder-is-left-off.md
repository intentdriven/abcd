---
schema_version: 1
id: "iss-2612281626213985"
slug: "an-absent-agent-folder-is-left-off"
severity: "nitpick"
category: "documentation"
source: "review-followup"
found_during: "review of the write protection"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/writewall/list.go"
remedy: "Say in commands/implement.md that a folder which is not there, in a home the run works in, is left off without a line"
---

An agent tool's folder that is not there, in a home that is itself the checkout the run works in, is left off the protected list with no line printed (internal/core/writewall/list.go, the loop over unlessWorkedIn, whose comment calls it nothing to tell of). commands/implement.md says that a folder of that list which holds the checkout or lies inside one is left writable and the gate says so, and that the gate says so where a folder stays refused; neither passage gives this exception.
