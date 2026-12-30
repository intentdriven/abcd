---
schema_version: 1
id: "iss-2612301318564989"
slug: "with-the-connected-review-taken-out"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the change that joins connected reviews and Codex places in a build"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/connected_start.go"
remedy: "Where no connected review is in use, count only the connected places already asked, so a waiting or held one no longer keeps Codex from its place."
---

With the connected review taken out while a Codex place and a waiting connected place both stand, the Codex place is judged first and its review goes to the host, because the waiting connected place still counts as the model's, although it is about to go to the host too. The loss is one Codex review, on the safe side. What is sent does not change.
