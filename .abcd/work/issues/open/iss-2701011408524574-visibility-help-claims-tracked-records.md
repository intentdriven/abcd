---
schema_version: 1
id: "iss-2701011408524574"
slug: "visibility-help-claims-tracked-records"
severity: "minor"
category: "ux"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/prompt_help.go"
remedy: "Show the sentence only where git tracks a record, or word a second one for a block kept narrow; test first a narrow block with only .abcd/config.json tracked and expect no mention of records."
refines: [iss-2610031236155833]
---

In a public repository whose abcd block is already narrow and where git tracks nothing below .abcd/ but a settings file, the visibility question says that .abcd/ holds records git tracks and cannot hide. HelpIn shows that sentence whenever the block would be written narrow (internal/core/ahoy/prompt_help.go:288-294), which is also true of a block kept narrow with no tracked record. The person chooses a visibility on a statement that is false for their repository.

Added 2 January 2027: the opposite case fails too. Where the abcd block still holds the /.abcd/ line and git tracks records below .abcd/, HelpIn leaves the sentence out, because the block is not planned as narrow while that line stands (internal/core/ahoy/ignore_line.go, planIgnoreBlock). The public choice then says that all of .abcd/ is ignored and the records stay unpublished, while the tracked ones are published with the code. A person may take those records for private. Showing the sentence wherever git tracks a record, and nowhere else, mends both cases, provided its words also fit a block that keeps the full line. Read in the code, not run.
