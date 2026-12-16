---
schema_version: 1
id: "iss-2612161025142639"
slug: "the-guard-s-host-held-reading-does-not"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/hostheld.go"
remedy: "refuse as unreadable a live glob qualifier that carries code, a parenthesised group straight after a word holding a glob character whose text opens with e or plus followed by a delimiter, with fail-first rows in TestHostHeldShapes for the e form and the plus form and plain rows for an ordinary subshell after a glob-free word"
---

the guard's host-held reading does not model zsh's glob qualifiers: a glob followed by a parenthesised qualifier whose e or plus form holds code, such as ls of a star with an e qualifier whose single-quoted text deletes the REPLY variable's path, runs that code under zsh for each match while the reading takes the quoted text as an argument and reads the line clean; bash refuses the line, so the two shells read it apart
