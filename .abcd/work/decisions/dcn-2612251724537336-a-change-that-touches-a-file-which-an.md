---
id: dcn-2612251724537336
slug: a-change-that-touches-a-file-which-an
date: 2026-12-25
door: two-way
risk: low
reverse: "withhold the figures again for such a change, in the withholding rule of spc-2612251258288381 and internal/core/embargo"
files: [".abcd/development/specs/open/spc-2612251258288381-every-commit-and-pull-request-abcd.md"]
on_auto: true
---
2026-12-25 — A change that touches a file which an unpublished private fix also changes, without holding that fix, keeps its review figures. This replaces a decision of 25 December that had such a change show the neutral line, which is removed before it landed. Whoever does the work, a person or a session, is told on their own machine that the change touches such a file, and how to declare it private where it carries the fix; nothing public says so. Grounds: a figure withheld for that reason would let the public tell which file a private report concerns, and adr-2610120558328615 allows nothing public to hint that an advisory exists. The price is that a fix which reaches a branch in another form is withheld only where someone declares it.
