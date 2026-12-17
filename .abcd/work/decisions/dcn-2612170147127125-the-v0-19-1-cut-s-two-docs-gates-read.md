---
id: dcn-2612170147127125
slug: the-v0-19-1-cut-s-two-docs-gates-read
date: 2026-12-17
on_auto: true
---
2026-12-17 — The v0.19.1 cut's two docs gates read only what changed since v0.19.0, as the v0.19.0 cut did (dcn-2612130609166206). Direction A covers the 12 pinned brief chapters changed since af9a62fc3c, plus the unpinned adapters chapter that changed too. Direction B covers all five surfaces. The docs-currency pass covers the 33 command, docs and agent pages changed since then. All three read an export of main at e1d348dd7d with a binary built from it; the one merge still to come before the cut, pull request 2156, changes only a test file and two records, which no docs gate reads. Grounds: the chapters that did not change stand on the v0.19.0 run, the release is additive, so the full tier applies to what changed, and the cut needs to happen while the person is away. Reverse: run both directions over every pinned chapter, and the docs pass over every page, before the next cut.
