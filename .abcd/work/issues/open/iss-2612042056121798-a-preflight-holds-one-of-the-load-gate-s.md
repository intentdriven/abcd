---
schema_version: 1
id: "iss-2612042056121798"
slug: "a-preflight-holds-one-of-the-load-gate-s"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "landing queue, 4 December, about 20:55 GMT"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Let a narrow run started inside a preflight that already holds a whole-run place take that place's capacity rather than queue behind other narrow runs, or count such a preflight as not holding its whole-run place while it waits, so a held place is never idle behind the narrow queue. Name the case in the waiting line meanwhile."
---

A preflight holds one of the load gate's whole-run places while its audit stage waits in the narrow queue, so with the narrow places full the gate can sit with every whole-run place taken and no preflight moving. On 4 December from about 19:56 to past 20:55 GMT, three preflights held all three whole-run places while each audit stage's go test waited behind 23 narrow runs, four of them loop-package tests of up to an hour; load stayed near 15 on 16 cores, so the machine sat mostly idle while landing stopped.
