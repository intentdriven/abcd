---
schema_version: 1
id: "iss-2612300933133935"
slug: "session-title-does-not-say-which"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sessionname/title.go"
remedy: "Put the main checkout folder's name, made safe and cut short, in front of the title abcd sets (repository, colon, name, then the version); read abcd's own title of that shape as the bare name wherever titles are compared; leave a title the person gave, and keep the repository a title already names."
---

A session's title does not say which repository its window belongs to. A person running several terminal windows in several repositories sees titles of a session name and a version alone, such as Dave (v0.19.3), and finding one repository's window is slow. The title should carry the name of the repository's main checkout folder in front of the session name.
