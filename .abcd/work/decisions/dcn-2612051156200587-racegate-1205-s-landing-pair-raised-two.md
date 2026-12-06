---
id: dcn-2612051156200587
slug: racegate-1205-s-landing-pair-raised-two
date: 2026-12-05
---
2026-12-05 — racegate-1205's landing pair raised two notes, neither blocking. The race-hold window (a stage slower than two minutes to show its go test -race lets one more run in) is captured as iss-2612051156116420 and deferred to a follow-up lane: it already exists at load.race_runs 1, the change does not widen it, and race_runs stays at 1 until the person raises it. The unsanitised 12-character old-HEAD print in scripts/preflight-receipt.sh still is deferred with no issue: only the person's own environment reaches it, so no boundary is crossed; it is folded into that follow-up lane as a consistency fix. Reverse by fixing both on racegate-1205 before it lands.
