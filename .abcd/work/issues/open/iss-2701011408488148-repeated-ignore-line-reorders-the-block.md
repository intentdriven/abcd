---
schema_version: 1
id: "iss-2701011408488148"
slug: "repeated-ignore-line-reorders-the-block"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/ignore_line.go"
remedy: "Part the file by position, taking the lines between the markers in their order rather than by counting; test first that a repeated line below the block leaves the block lines in order and that a yes still applies after such a line is added."
---

Where a line of the block that abcd keeps in .gitignore also stands below that block, setup reads the lines of the block in the wrong order. readIgnoreFile counts the first copy of such a line as the outside one (internal/core/ahoy/ignore_line.go:155-166), so the line of the block is taken from below it. Judgements that depend on order then read another file than the one there. A copy of an earlier block line added below while the question about the /.abcd/ line is open makes setup refuse the yes, saying that the block changed.
