---
id: dcn-2612131700218932
slug: a-symlink-walk-past-the-40-link-cap-is
date: 2026-12-13
door: two-way
risk: low
reverse: "Have occupancy's callers of the shared walker join the remaining components as written when it returns not ok, as occupancy.landing did before, and record a decision superseding this one"
files: ["internal/core/guard/walkpath.go", "internal/core/occupancy/occupancy.go", "internal/surface/cli/hook_occupancy.go"]
on_auto: true
---
2026-12-13 — A symlink walk past the 40-link cap is refused by every caller of the one shared walker, occupancy included, and never finished by joining the rest of the path as names (the drain hand-back on iss-2612092200075962). The walker moves to internal/fsutil, returning (path, ok) with the guard's counting (a hop past 40 is not ok). occupancy.CheckPath and CheckRecordPath deny a write whose walk is not ok with a refusal of their own that names the cap; the file-tool hook tells that refusal apart before its record and shared-checkout branches and denies it with a label of its own, never through its fail-open branch; treeOf, which only tests call, is deleted rather than kept on the old walk. Grounds: a check that cannot say where a write lands fails closed (fail-safe defaults, Saltzer and Schroeder; OWASP's fail-securely principle), as the guard already does (walkedCritical, StageWriteRefusal); Go's own filepath.EvalSymlinks returns an error past its link limit rather than a guess; and the refusal costs no write on the reading the kernel takes, since the kernel fails a path through that many links with ELOOP (Linux follows 40, macOS 32). The cleaned reading both checks also judge can, in a contrived spelling (a .. after a link), refuse a write the kernel would complete; the guard's stage-write check already refuses that same case, and the cost is accepted. On the security rule: the divergence is abcd's own (both walkers are abcd code) and opens no route today, because the kernel refuses the same path; it is a consistency fix, not an advisory. The cap stays 40: a chain of 33 to 40 links on macOS is followed by the walker and refused by the kernel, which errs on the side of judging more, not less.
