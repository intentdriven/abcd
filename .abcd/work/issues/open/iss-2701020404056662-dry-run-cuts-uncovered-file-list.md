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
remedy: "Either let nameUncovered list each file in full, made safe for display, or change the brief and commands/ahoy.md so that they name ? as the only complete list. Begin with a test of a dry run over four or more files that expects every name."
---

The dry run of setup shows only part of what a yes would expose. When replacing the /.abcd/ line is on offer, abcd ahoy --dry-run gives three file names, shortening long ones in the middle, plus a number for the others, because nameUncovered (internal/core/ahoy/ignore_line.go) reuses the shortened sentence of the question itself. Two texts promise more: .abcd/development/brief/05-internals/03-configuration.md has the full list available both behind ? and from a dry run, and according to commands/ahoy.md a dry run reports identical lines and files. Someone without a terminal, or someone reading output an agent produced, therefore has no way to learn every file that git would begin to list. The one complete view is ? at the interactive question.
