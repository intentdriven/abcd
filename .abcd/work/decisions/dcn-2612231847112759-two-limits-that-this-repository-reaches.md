---
id: dcn-2612231847112759
slug: two-limits-that-this-repository-reaches
date: 2026-12-23
door: two-way
risk: low
reverse: "Build both repairs before the cut."
on_auto: true
---
2026-12-23 — Two limits that this repository reaches in 2027 are carried past the cut after v0.19.1: the 20,000 records that one resolver reads (iss-2612231845443500, between about 25 April and 2 June 2027) and the 64 MiB of history that the site build reads (iss-2612231845474218, about October 2027 and not before June). Both are graded major, because each would stop the landing of ordinary changes, and a date some months away is a ground for deferring and not for a lower grade, as for the store limit of iss-2611262132147121 (dcn-2611262132038983). Nothing breaks in this release. Both repairs are small, need no migration and are built for the next release.
