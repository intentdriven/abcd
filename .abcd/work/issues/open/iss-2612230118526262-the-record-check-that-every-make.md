---
schema_version: 1
id: "iss-2612230118526262"
slug: "the-record-check-that-every-make"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/lint.go"
remedy: "In internal/core/lint, keep the records of each folder once read for the length of one run (LintAt), and give each rule only the folders it asks for today: some rules work out what exists from the set they are given, so a wider set would change what they accept. Work out the real path of the repository's root once per run, but go on checking each file's own path, which is what catches a file reached through a linked folder. Leave the prose rule's own list of files alone. Test that one run opens a record at most a fixed number of times, and that the findings on a repository with known faults stay the same."
---

The record check that every make preflight, make precheck and CI run starts with opens each record about a dozen times. On 23 December 2026 one run took 15.8 seconds over about 9,350 records on a busy machine, where the same check over the docs took 1.8. Eleven times in one run a rule reads the record folders again for itself, nine of those times all of them, and most reads work out the real path of the repository's root again as well. In a profiled run, 10.7 of 12.5 seconds went on opening files and asking about paths, not on checking anything. The time grows with every record filed and with every rule that reads the folders, and about 150 records were filed a day in December.
