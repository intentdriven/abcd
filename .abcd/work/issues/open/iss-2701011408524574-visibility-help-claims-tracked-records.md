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

Added 2 January 2027: there is a mirror case. Take a repository where git tracks records below .abcd/ and the abcd block keeps its /.abcd/ line. planIgnoreBlock (internal/core/ahoy/ignore_line.go) does not plan such a block as narrow until a yes takes the line out, so HelpIn drops the caveat. Somebody choosing public then reads that nothing below .abcd/ goes to git and that records remain local. That is wrong for every record git already tracks: it is published along with the code, and its owner may have believed it private. One rule would cover this case and the one above: attach the caveat exactly where git tracks a record, in words that are also true of a block with the full line. Read in the code, not run.
