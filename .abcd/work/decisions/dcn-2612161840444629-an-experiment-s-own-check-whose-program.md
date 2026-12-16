---
id: dcn-2612161840444629
slug: an-experiment-s-own-check-whose-program
date: 2026-12-16
door: two-way
risk: low
reverse: "Have checkStarts in internal/core/matrix/declaredcheck.go follow a link inside the commit and require an executable file at its end, and take the link cases out of TestAnExperimentsCheckThatCannotRunIsRefusedByName"
files: ["internal/core/matrix/declaredcheck.go"]
on_auto: true
---
2026-12-16 — An experiment's own check whose program is a link in the frozen commit is refused before the plan is shown, and the refusal asks for the file the link leads to. It refines point 2 of dcn-2612161424522261, which takes a path that is an executable file of the commit. Grounds: a link that leads to a file that cannot run, to a folder or to nothing would be written as every copy's failure, and a repository loses nothing by naming the file itself. Rejected: following the link inside the commit, with a bound on the hops and a refusal of one that climbs out, which is more code for a case a one-word change settles. Serves itd-2612141509467149, spc-2612160118357936 step 6.
