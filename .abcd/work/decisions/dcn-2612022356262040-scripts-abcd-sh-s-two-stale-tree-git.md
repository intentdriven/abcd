---
id: dcn-2612022356262040
slug: scripts-abcd-sh-s-two-stale-tree-git
date: 2026-12-02
---
2026-12-02 — scripts/abcd.sh's two stale-tree git reads (one for-each-ref listing and one first-parent log) run with no deadline. Grounds: there is no portable bound in plain shell, since macOS ships no timeout and a watchdog of its own (a background sleep that kills the read by its pid) would start two more processes and a kill path on every verb, costing more than the reads; both reads are local, start no network and no hook, the log no longer verifies signatures (--no-show-signature), and the log is bounded by the first-parent changes HEAD lacks. To reverse: wrap both in timeout, or gtimeout where only that is installed, when command -v finds one, and leave them bare where neither is.
