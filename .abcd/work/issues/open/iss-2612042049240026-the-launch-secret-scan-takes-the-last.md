---
schema_version: 1
id: "iss-2612042049240026"
slug: "the-launch-secret-scan-takes-the-last"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "cliout-1204 group B launch summary lab"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/adapter/scanner/identity.go"
remedy: "Refuse ordinary words as the login by adding them to genericAccountNames in internal/adapter/scanner/identity.go, with a test that a HOME ending in such a word raises no username finding."
---

The launch secret scan takes the last folder of HOME as the login, so a HOME whose last folder is an ordinary word such as home turns every use of that word in the launch payload into a username finding; a group B lab run saw 513 false hits this way.
