---
schema_version: 1
id: "iss-2612241345022334"
slug: "lifeboat-leaves-records-out-past-20000"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "building iss-2612231845443500, 24 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/plan.go"
remedy: "Raise maxPlanFiles to 200,000, the record resolver's figure, and leave the bound on bytes, 512 MiB, as it is, since that is what protects memory. The bound on reading a lifeboat back follows it. Raising maxPlanFiles alone is not enough: `Plan` lists each folder through `ctx.ListDir`, which reads at most maxDirEntries, 50,000 (internal/core/lifeboat/probe.go), and drops the flag that says the list was cut, so list the record folders through `listDirNoted` and record an omission where a list was cut. Say in the comment that the figure stops a runaway tree and is not a size to stay under. Test through an inner figure the test sets, so that the test need not build 200,000 files."
---

A lifeboat of a repository with more than 20,000 records leaves the rest out. `maxPlanFiles` in `internal/core/lifeboat/plan.go` bounds one plan at 20,000 files; a file past it is listed as left out, with the reason that the plan's size ceiling was reached, and the pack goes on. Reading a lifeboat back uses the same figure. On 24 December 2026 `abcd disembark plan` listed 7,305 files for this repository, 6,326 of them issues. At the growth of issues and intents measured that day, 34 to 61 a day, the limit is reached between about July 2027 and January 2028. The count was measured and the dates calculated; what happens past the limit was read in the code.
