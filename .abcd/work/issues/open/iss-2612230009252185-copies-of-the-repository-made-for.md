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

## Note, 24 December 2026, eleventh round

On 24 December, with the disk near its floor, 89 GB lay in two of these folders (`verify`, `review-copies`). Finding which copies could go took four scripts in one morning: which folders belong to finished work, which are whole copies, which files git lacks. A first way of checking would have taken seven hours (estimate); the second took 11 minutes for 838 folders and 12.7 million files, since `git archive` gives each file its commit's date, so that only the files with another date needed hashing. It found 155 GB of finished work and kept 475 small files that git did not have. A second session checked 16 copies of its own in under two minutes: six held something that no commit held. The listing this record asks for could say that for each copy before a removal is offered.

## Note, 24 December 2026, twelfth round

Seen again on 24 December. At the end of a long review an agent found its own trial copies by hand, about 9 GB, and wrote its own list of what may go, since nothing says which session or agent made a folder or what still needs it. It could not delete four of them, about 780 MB: the guard refused, each being a whole repository, so they wait for the person. A copy that abcd made for the session and marked as its own could be removed by that session once abcd has shown that it holds nothing git lacks.

## Note, 24 December 2026, thirteenth round

On 24 December old review and test copies were 102 of the 138 GB in one account's abcd folder (reported), and no command clears them.
