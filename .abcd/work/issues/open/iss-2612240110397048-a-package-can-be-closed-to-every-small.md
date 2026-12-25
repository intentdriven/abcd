---
schema_version: 1
id: "iss-2612240110397048"
slug: "a-package-can-be-closed-to-every-small"
severity: "minor"
category: "future-work-seed"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, sixth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/load_wait.go"
remedy: "Let a whole run name a package it holds at the load gate, queue small runs of that package behind it and start them when it ends; a test holds a package, asks for a small run of it and sees it start only after."
---

A package can be closed to every small run for hours, by a word passed between sessions. On 24 December 2026 no test of `internal/core/implement/loop` was to be run until a release's race stage was through. A branch then gained four commits whose new tests had never run (counted), for more than an hour and still going when reported, and two other branches waited too (counted); both of its reviewers had to judge by reading. The load gate has no way to hold a package. iss-2612231149538121 asks that a named short run may start during another run's race stage; this is the other side, a package that must wait for a whole run. Any project with one large package and several branches can meet it.
