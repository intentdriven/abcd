---
schema_version: 1
id: "iss-2612230014491608"
slug: "the-guard-reads-unset-cdpath-and-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/sourced.go"
remedy: "In lineSetsCdpath (guard/sourced.go), pass over a fixed unset, and an assignment to the name whose value is fixed and empty. Leave a session that has its own CDPATH refused, as dcn-2612112024191957 rules. Test these as allowed in a session without CDPATH: unset CDPATH; cd build && make > make.log, the same with && after the unset, CDPATH= cd build && make > make.log, and (unset CDPATH; cd \"$dir\" && pwd > where.txt). Test unset CDPATH; CDPATH=/x; cd sub && touch y as still refused."
---

The guard reads unset CDPATH, and an empty CDPATH= before a cd, as setting a search path for cd, when both switch it off. A line such as unset CDPATH; cd build && make > make.log is then refused as a write into a lab's records. This is a common safe opening in build scripts, and the refusal does not mention CDPATH. The guard's older reader of cd gets both forms right, since iss-2610111730597708.
