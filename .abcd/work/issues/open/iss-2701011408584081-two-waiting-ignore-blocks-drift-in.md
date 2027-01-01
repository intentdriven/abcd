---
schema_version: 1
id: "iss-2701011408584081"
slug: "two-waiting-ignore-blocks-drift-in"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "a second reading of older changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/gitignore.go"
remedy: "Have the waiting path report that there are two blocks and name the act that mends it; test first that a run over two waiting blocks says so."
---

With two abcd blocks in .gitignore that both wait for the yes about the /.abcd/ line, each run reports the file as drifted, and a run that gets no yes neither mends it nor says why. gitignoreBlockDrifts reports two blocks before it looks at the waiting question (internal/core/ahoy/gitignore.go:153-160), and addMissing, the one write such a run makes, returns without a word when no line is missing (lines 304-307). The person runs setup again and meets the same gap.
