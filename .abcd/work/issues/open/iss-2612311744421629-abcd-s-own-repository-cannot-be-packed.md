---
schema_version: 1
id: "iss-2612311744421629"
slug: "abcd-s-own-repository-cannot-be-packed"
severity: "major"
category: "bug"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Name every match in the refusal by file, line and kind; have `disembark plan` run the same scan or say that it did not; stop the scanner reading a section number as an address. Test: a tree with two findings in two files has both named; a section number cited in prose packs; the plan of a tree the pack would refuse says so or says it did not scan."
---

abcd's own repository cannot be packed into a lifeboat. `disembark plan` succeeds and `disembark pack` then exits 2 on hard-fail findings that are false: four section numbers of a specification read as network addresses, in one ADR and one planned intent, and four sample addresses on a line of iss-307 that carries the lint's allow mark. One computer counted two more, of the account-name kind, in the graveyard's history file, so the count varies between computers. The refusal names only the first match and says to fix at source. The plan never runs the scan and says nothing about it, which only the brief's disembark chapter records. iss-2610141947553722 holds the same reading of section numbers by `abcd lint`.
