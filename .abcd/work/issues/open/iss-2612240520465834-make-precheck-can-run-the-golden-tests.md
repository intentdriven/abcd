---
schema_version: 1
id: "iss-2612240520465834"
slug: "make-precheck-can-run-the-golden-tests"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "cmd/precheck-audits/main.go"
remedy: "In `linesPlan`, leave the packages of `whole` out of the runs chosen by name. Keep the golden tests of a changed named package. Test, seen to fail first: a plan in which a package of `whole` changed and holds a golden test names that package once; a changed named package still gets its golden tests."
---

`make precheck` can run the golden tests of a changed package twice. The packages it always runs in full (`PRECHECK_AUDIT_PACKAGES`) run first, with all their tests. The last line then runs the golden tests of each changed package by name, also when it is one of them. `linesPlan` hands the choice one skip list, made of the full and the named packages. The named ones need their golden tests chosen, since only some of their tests run; the full ones do not. The second run has another `-run` pattern, so Go's test cache does not answer it. One of 18 kept logs shows the case: 29 seconds for two packages. About one merge in nine since 13 December touched such a package. At times it also costs one more turn at the narrow gate, where a wait can be long. Found by reading the code and the logs.
