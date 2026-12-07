---
id: dcn-2612062232589705
slug: the-v0-18-2-release-pair-security-note
date: 2026-12-06
---
2026-12-06 — The v0.18.2 release-pair security note on the dev-polarity test (lockstep_repo_test.go) is deferred to the post-cut leftover bundle: once launch pin has moved the catalog to the newest release, the test no longer refuses a merged edit moving it back one release, because the tree alone cannot tell that state from the window between a cut and its pin. It is bounded to a genuine archive of this repository one release back, needs a reviewed merge, and the next release gate refuses it. The remedy to weigh is a pin-state record written by launch pin that the test can read. Reverse by building that before the next cut.
