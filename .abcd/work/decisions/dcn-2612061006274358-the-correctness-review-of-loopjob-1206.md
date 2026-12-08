---
id: dcn-2612061006274358
slug: the-correctness-review-of-loopjob-1206
date: 2026-12-06
---
2026-12-06 — The correctness review of loopjob-1206 at b56162202 left one nit: AGENTS.md (its plain-pass and Go-step sentences) and a comment in internal/core/lint/buildcache_test.go still say CI's check job runs the plain passes and the format gate, which now run in the ubuntu-suite job while check (ubuntu-latest) only aggregates. Deferred to the first change after the cut that touches AGENTS.md, because fixing it now changes the head after its review and preflight, nothing reads the wording mechanically, and AGENTS.md sits two bytes under its size cap so the fix needs a size-neutral rewording. Reverse: fix it on loopjob-1206 before it lands, with a delta pair and a fresh preflight.
