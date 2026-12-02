---
id: dcn-2612021307051685
slug: abcd-s-own-branches-on-a-forge-are-named
date: 2026-12-02
---
2026-12-02 — abcd's own branches on a forge are named after the command that writes them, so the reservation branches move from abcd-reserved/** to abcd-reserve/**, beside abcd-spotcheck and abcd-status/**, which stay: the product thinker ruled on 2 December 2026, while abcd runs only in two accounts on one machine and in no other repository, that the inconsistency is fixed now rather than kept. One folder for all three (abcd/spotcheck, abcd/reserve/, abcd/status/) was weighed and set aside as three times the change for looks. Because the two accounts update at different times, the release that makes the change writes abcd-reserve/ and reads both names, so neither misses the other's holds; old branches drain as their holds end and the sweep removes them, and a later release drops the old read. It lands after the v0.18.0 cut, whose own hold lives under the old name, and before the next weekly cut, so both accounts take it from one release. Tracked by iss-2612021256509107. To reverse: a ruling that keeps abcd-reserved, made before the change ships.
