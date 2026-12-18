---
schema_version: 1
id: "iss-2612162318524663"
slug: "a-key-session-internal-term-keymode-go"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/term/keymode.go"
remedy: "Give the run's children the default disposition of SIGTTIN back when they are started, or read keys without ignoring the signal; a test reads the ignored signals a stand-in builder inherits and finds SIGTTIN not among them."
---

A key session (internal/term/keymode.go, StartKeys) ignores SIGTTIN for the process, and everything an experiment starts inherits that disposition. On a system whose sh keeps an ignored signal for the children it forks, a project check that expects a background reader of the terminal to stop on SIGTTIN fails on good code. A fault of behaviour only; no security claim.
