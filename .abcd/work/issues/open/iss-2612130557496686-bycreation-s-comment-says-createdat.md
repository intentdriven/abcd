---
schema_version: 1
id: "iss-2612130557496686"
slug: "bycreation-s-comment-says-createdat"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "runorder-1212 security review of 41c1915"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/loop.go"
remedy: "Reword the comment in the next change that touches loop.go; the edge needs a hand-edited state file."
---

byCreation's comment says createdAt keeps a checkout's runs strictly increasing, which now holds only for a clock that does not step back across a second, and a hand-edited state can put a stamp at one second past now. Found by the runorder-1212 security review of 41c1915.
