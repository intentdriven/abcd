---
schema_version: 1
id: "iss-2701020404056662"
slug: "dry-run-cuts-uncovered-file-list"
severity: "minor"
category: "inconsistency"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/ignore_line.go"
remedy: "In nameUncovered write every file, safe for a terminal, in place of the cut list, or correct the brief and commands/ahoy.md to point to ? alone; test first a dry run over more than three files that expects each name."
---

abcd ahoy --dry-run does not list the files a yes to replacing the /.abcd/ line would uncover. The offer is reported with three file names, long ones cut in the middle, and a count of the rest: nameUncovered (internal/core/ahoy/ignore_line.go) builds it with the same short sentence the question uses. .abcd/development/brief/05-internals/03-configuration.md says a long list is whole behind ? and in a dry run, and commands/ahoy.md says the dry run gives the same lines and files. A person off a terminal, or reading the dry run an agent ran, cannot see which files git would stop ignoring; only ? at the question in a terminal shows them all.
