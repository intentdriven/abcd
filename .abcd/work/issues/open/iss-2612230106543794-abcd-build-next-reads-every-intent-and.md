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
