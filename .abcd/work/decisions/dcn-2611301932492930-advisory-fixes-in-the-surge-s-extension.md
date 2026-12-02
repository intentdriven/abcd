---
id: dcn-2611301932492930
slug: advisory-fixes-in-the-surge-s-extension
date: 2026-11-30
---
2026-11-30 — Advisory fixes in the surge's extension (to 01:00 Wed 02/12) are worked without reserving their private record ids on origin. A reservation branch names its id and footprint in public, and the embargo check refuses a private record id in anything made public. Instead, each fix checks abcd peers for live holds on its files by hand, and its commits, branch, PR title and body name neither the advisory nor the hole: they describe the hardening plainly, and pass abcd embargo check --range and --file before the push and the PR. Grounds: the SECURITY rules keep an unpublished advisory out of every commit, PR and record until its fix ships. Reverse: once a fix ships, its record can be reserved and resolved in the open like any other.
