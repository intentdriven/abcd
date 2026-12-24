---
schema_version: 1
id: "iss-2612231534317664"
slug: "a-go-build-cache-cleared-while-tests-run"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/implement_load.go"
remedy: "Have implement load know the messages of a lost cache, say that the cache was lost and the code was not judged, and run the command again in the place it held."
---

A Go build cache cleared while tests run reads as broken code. On 23 December 2026 the cache was cleared by hand to free disk space, and two runs then failed with messages that blame the code: could not import, and package time is not in std. Each had taken about 25 minutes of queue time (measured from their logs), and both had to be run again from the back of the queue. Any Go project has the same, and other languages have caches with the same weakness.
