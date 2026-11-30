---
schema_version: 1
id: "iss-2611301329282941"
slug: "testpersonquotesstayslinearonunclosedcod"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/personquote_test.go"
remedy: "Retry the comparison in assertScalesLinearly: on an over-bound large run, re-measure the small input and run the large one again, up to three attempts, passing if any is within its bound; each attempt stays cut off at its bound so a superlinear cost fails all three. Prove with a seam that a quadratic judge is still reported and a single slow large run is not."
resolution: "scalesLinearly, which assertScalesLinearly calls on the wall clock, measures both sizes again, up to three attempts, when one large run goes over its bound, so a load spike over that one run no longer fails a linear cost; each attempt stays bounded, and tests on a fake clock show a quadratic cost is still reported and one slow large run is not"
impact: fix
---

TestPersonQuotesStaysLinearOnUnclosedCodeSpans failed on the nightly macOS race shard (run 46416598075, job 141840764233) with blankCodeSpans linear: 16491 bytes took 757µs and 4194876 bytes went over the 1.155s bound while the internal/core/lint package ran 1042s on a heavily loaded runner. assertScalesLinearly in internal/core/lint/personquote_test.go takes the fastest of five timings of the small input but runs the large input once, so one load spike during the single large run fails a linear cost.
