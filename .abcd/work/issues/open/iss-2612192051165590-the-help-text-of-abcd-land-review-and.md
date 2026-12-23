---
schema_version: 1
id: "iss-2612192051165590"
slug: "the-help-text-of-abcd-land-review-and"
severity: "minor"
category: "bug"
source: "review-followup"
found_during: "gemrev-1218 round-4 review"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/land.md"
remedy: "Reword the line in commands/land.md to say an unusable answer exits 1, records no return and is kept as the .unusable.md file for reading, as the help text already does."
---

commands/land.md (gemrev-1218, near line 516) still says an unusable answer from abcd land review exits 1 and writes nothing, while a few lines later the same page, the help text and the code keep that answer beside the target as a file ending .unusable.md.
