---
schema_version: 1
id: "iss-2612240110452881"
slug: "a-login-fault-during-abcd-land-reads"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/claim/announce.go"
remedy: "When git reports that it could not get a login, say which git settings files it read and which login helper is set, or that none is, and check the login once before the first announcement; a test lands with no helper set and finds both named and nothing posted."
---

A login fault during `abcd land` reads like a network fault. On 23 December 2026 three attempts (23:06, 23:11 and 23:12) were made before the cause was seen, each after minutes of announcements, about 10 minutes in all (measured). The refusal says that the status branches could not be read from origin and carries git's own text, which here was that it could not read a user name; it does not say which git settings file or login helper git used (read in `internal/core/claim/announce.go` and `remote.go`). The cause that night was an overwritten git configuration (iss-2612232316506102). iss-2612232307346739 is about the silent minutes before it. Any project whose remote needs a login can meet it.
