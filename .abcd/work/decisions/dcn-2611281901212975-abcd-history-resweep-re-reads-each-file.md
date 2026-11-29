---
id: dcn-2611281901212975
slug: abcd-history-resweep-re-reads-each-file
date: 2026-11-28
---
2026-11-28 — abcd history resweep re-reads each file before replacing it and skips one whose bytes changed since the sweep read them; the re-read and the atomic rename are two steps, and it holds no store writer's lock across them. Grounds: the stores it reads share no lock (the transcript records' writer flocks a lock file beside the records, the findings list takes its own lock in its folder, the memory notes' writer flocks the abcd home folder, and the private idea verdicts take none), so taking each writer's lock would mean one lock rule per store reached into from outside its package. A writer that replaces a file between the re-read and the rename can still have its change replaced. To reverse it: export a lock helper from each store's package and hold it around the re-read and the rename for that store.
