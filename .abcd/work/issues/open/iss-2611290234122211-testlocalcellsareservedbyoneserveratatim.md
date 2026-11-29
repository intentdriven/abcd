---
schema_version: 1
id: "iss-2611290234122211"
slug: "testlocalcellsareservedbyoneserveratatim"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "landing #1874"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/localserver_test.go"
remedy: "In the test's dispatch check, wait (bounded, as gone() already does) for the cell's pid file to name a pid before asserting the server is alive; prove the race first by delaying the fake's pid write"
---

TestLocalCellsAreServedByOneServerAtATime fails now and then under -race (CI, 2026-11-29, on an unrelated change): 'a copy of local-b ran with its server down'. Its fake server is a shell that writes its pid file and then execs sleep, and its serverSpec names no base address, so localServer.start returns as soon as the process starts, without waiting for anything. A copy can then be dispatched before the shell has written the pid file, and the test's pidIn reads 0. The code under test is right; the test's check races its own fake.
