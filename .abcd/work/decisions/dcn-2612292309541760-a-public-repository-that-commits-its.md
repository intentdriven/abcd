---
id: dcn-2612292309541760
slug: a-public-repository-that-commits-its
date: 2026-12-29
door: two-way
risk: low
reverse: "A new decision adding a visibility value for this, or removal of the question about the line from internal/core/ahoy/ignore_line.go with its tests."
files: ["internal/core/ahoy/ignore_line.go", "internal/core/ahoy/gitignore.go"]
rule_texts: ["commands/ahoy.md", ".abcd/development/brief/04-surfaces/01-ahoy.md"]
rule_texts_edited: true
on_auto: true
---
2026-12-29 — A public repository that commits its records takes no further visibility value: the answer the person gives at setup is the declaration, settled by the technical facilitator on auto for iss-223. A record git tracks below .abcd/development/, .abcd/work/ or .abcd/memory/ says the records are committed, and setup then writes the narrower block, without the line /.abcd/. Where the block already holds that line, only a yes typed at a terminal takes it out, and a no keeps it; until then the block stays where it stands. The line /memory/ stays under public visibility: a record git tracks below .abcd/ says nothing about the root memory/ folder. Grounds: what git tracks already says whether the repository commits its records, and the one act that lets git commit what it ignored before is asked at a terminal (a check against mistakes, not a wall), so a further value would state the same thing a second time and could disagree with git. Rejected: a third visibility value, and leaving the line out for every public repository, which would publish records nobody meant to commit. This leaves dcn-2609150000000003 as it is: the committed declaration it rules on, for a repository that has committed nothing yet, stays with itd-2609151516525843.
