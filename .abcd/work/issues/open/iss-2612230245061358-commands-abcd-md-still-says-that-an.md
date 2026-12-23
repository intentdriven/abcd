---
schema_version: 1
id: "iss-2612230245061358"
slug: "commands-abcd-md-still-says-that-an"
severity: "minor"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/abcd.md"
remedy: "Give commands/abcd.md the exception the brief's chapter has: an ingested review leaves nothing to do, unless its verdict left a check owed, and then the answer names the issue that carries it and the command to run again."
refines: [iss-2610262033235782]
---

commands/abcd.md still says that an ingested review of a shipped intent leaves nothing to do. Since iss-2610262033235782 was fixed, abcd <itd-N> names an owed re-run and gives its command when the verdict left a check open, and the brief's chapter on the board says so too. The command page has the same paragraph and was missed. The effect is small, because the command's own answer is right.
