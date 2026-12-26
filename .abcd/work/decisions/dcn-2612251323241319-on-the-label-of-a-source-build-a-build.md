---
id: dcn-2612251323241319
slug: on-the-label-of-a-source-build-a-build
date: 2026-12-25
door: two-way
risk: low
on_auto: true
---
2026-12-25 — A plain go build or go run gives a build whose label reads dev. Among the criteria of itd-2612161516007424 is one that allows dev only where there is no release tag; its rule is left standing, and this further case is written into the intent as a scope condition. Correction of 25 December 2026: the record first said that the product thinker had approved that criterion, but what they approved was nine points in plain words, and the wording of no criterion was before them. Grounds: the stamp on a label can come only from one of abcd's build recipes. Looking it up as the program runs would mean reading a checkout that may no longer be the one built. The spec has the stamp applied by the Makefile, by scripts/abcd.sh and by the dogfood build, so a build or run of abcd by any other route reads dev as well. The person hears of this when they return. Reversing it means that a program with no stamp looks its label up while running.
