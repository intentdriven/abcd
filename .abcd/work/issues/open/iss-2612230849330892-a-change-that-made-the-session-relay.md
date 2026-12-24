---
schema_version: 1
id: "iss-2612230849330892"
slug: "a-change-that-made-the-session-relay"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/server_bounds_test.go"
remedy: "Give one reader several times more queued bytes than the others, cross the ceiling by sending to a small one, and require that only the large one is ended. Test: make enforceTotal choose the connection just sent to; the test must fail."
---

A change that made the session relay drop a reader that keeps up, in place of the one holding the most unsent bytes, would pass the tests. The relay picks the right connection today; only its test is missing. TestTheQueuesTogetherAreBounded says the connection with the most waiting is dropped. It sends the same frames in turn to six readers, and the only other connection holds nothing. It asserts that some reader is ended, that the sender is not and that the total stays under the ceiling. enforceTotal (server.go) could take any connection with bytes waiting and all three would still hold. No other test sets the relay-wide ceiling. Found by reading the code; no test was run.
