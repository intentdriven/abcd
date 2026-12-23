---
schema_version: 1
id: "iss-2612230006447622"
slug: "the-board-line-that-names-owed"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reflect/owed.go"
remedy: "In reflect.Owed, read each shipped record's release once and build a map from release to intents before the loop, and take the records the board has already loaded. That removes nearly all the reads with nothing kept on disk. Do not keep the answer per release: it also depends on the current records, so a kept answer could hide an owed retrospective. Resolve the checkout's root once in the board's command and pass it down."
---

The board line that names owed retrospectives costs about 0.4 seconds on every bare abcd here, and more with each release until the retrospectives are written. For every release without one, back to the oldest that has one, it lists that release's shipped intents with a git process and then reads every shipped record again to find its release: 23 git processes and about 3,500 file reads on 22 December 2026, up to a limit of 40 releases. The board also asks git for the checkout's root 15 times in one run. The line was added in 70c56afc01.
