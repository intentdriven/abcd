---
schema_version: 1
id: "iss-2612230106543794"
slug: "abcd-build-next-reads-every-intent-and"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/check.go"
remedy: "In implement/loop/check.go, let check take the intents and specs its caller already holds and call intent.ReadyIn. Keep its own loading for callers that ask about one intent. Test by counting the loads in one build next over several planned intents."
---

abcd build next reads every intent and every spec twice for each planned intent it considers. With 54 planned intents that is about 87,000 file reads, where about 800 would do. By estimate it adds some seconds to each pick, and it grows with every intent. The function that judges against stores already loaded exists for this caller (intent.ReadyIn), and its caller has loaded them, but it is not used.

Added 24 December 2026: `check` is not the only place. With a remote named `origin`, the pick calls `runFootprint` (`next.go`) for each intent that passed, and `specContent` (`reservation.go`) loads the whole spec store again to read one spec, although the caller holds it. The board's next-up does the same through `StatusPeers`. Hand the loaded store down there too, and count the loads in the test over the whole of `build next`, not over `check` alone. The time added is small (an estimate).
