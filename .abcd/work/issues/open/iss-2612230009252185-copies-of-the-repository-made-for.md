---
schema_version: 1
id: "iss-2612230009252185"
slug: "copies-of-the-repository-made-for"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/sweep/sweep.go"
remedy: "First have abcd sweep's dry run list these folders with their size and age. Then let --apply remove only a folder that carries a mark saying it is a disposable copy, written by whatever made it, or one the person names. Do not remove by age alone: the same place holds handovers and evidence that later sessions read (the SCRATCH rule). A command that makes a marked copy would give the mark a home."
---

Copies of the repository made for reviews and checks pile up in the machine's abcd folder, and nothing lists or removes them. The conventions tell every verifier to work on a full copy there. On 22 December 2026 they came to 86 GiB in one measurement, most of it made since 12 December, on a disk 95 per cent full. abcd sweep covers worktrees, branches and reservations, and the load gate trims only the Go build cache.
