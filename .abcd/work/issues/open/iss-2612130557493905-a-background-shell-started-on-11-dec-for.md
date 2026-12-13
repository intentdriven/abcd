---
schema_version: 1
id: "iss-2612130557493905"
slug: "a-background-shell-started-on-11-dec-for"
severity: "minor"
category: "process"
source: "agent-observation"
found_during: "process notes 13 Dec"
origin: researcher-authored
production_mode: hand-written
remedy: "Briefs and agents' own commands remove a named file the same command just wrote with rm -f --, or check for a mode that makes rm ask before removing it."
---

A background shell started on 11 Dec for the records-1211c rewrite sat 17 h 42 min on rm's prompt for a read-only file, with nothing to answer it, until it was stopped by hand on 13 Dec. iss-2611051719433203 covers watching for a stalled shell call; this cause, rm asking before it removes a read-only file, is a different one.
