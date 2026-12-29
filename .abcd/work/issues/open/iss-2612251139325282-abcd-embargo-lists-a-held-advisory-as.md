---
schema_version: 1
id: "iss-2612251139325282"
slug: "abcd-embargo-lists-a-held-advisory-as"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "friction round 21 of 25 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/embargo/status.go"
remedy: "In abcd embargo --list, and at a release cut in the private store's output alone, mark each advisory with no fix recorded whose private record names a file that changed on the default branch since the record was written, as one to look at again and never as fixed; write nothing about it to a public record, log or commit. Test over a faked store: a named file changed, a named file unchanged, a record naming no file."
---

abcd embargo lists a held advisory as ready to publish only from fix commits somebody recorded with abcd embargo fixed. For an advisory with no fix recorded, nothing at a landing or at a release cut suggests looking again: the command does not compare what the private record names with what has changed on the default branch since.
