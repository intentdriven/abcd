---
schema_version: 1
id: "iss-2701020238574336"
slug: "ahoy-connect-could-leave-a-config-no"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the provider setup"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/oracle/connect.go"
remedy: "Read what is about to be written, as every command reads the file, before the key is kept, before the call and again at the write; refuse where that read refuses, naming every stranded route, and have the read's own refusal say how to mend the file."
resolution: "A setup and every other writer of the file now read what they are about to write and write nothing where it would be refused. The setup names each route the new block would strand and changes none. A file already in that state is refused naming every such route and the hand edits that clear it, and choosing uses on it says so before any question."
impact: fix
---

abcd ahoy connect could leave the machine's provider configuration in a state every later command refuses. Where a route still names a provider whose block had been taken out, as the refusal of a second setup advises, connecting that name again with another model wrote the block without looking at the route, and every read then refused the file, choosing uses included. The same write could add a provider past the most a machine declares.
