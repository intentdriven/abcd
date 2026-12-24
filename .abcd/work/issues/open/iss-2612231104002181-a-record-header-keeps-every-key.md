---
schema_version: 1
id: "iss-2612231104002181"
slug: "a-record-header-keeps-every-key"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "review of a combined landing"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/history/store.go"
remedy: "Keep the known field names only."
---

Reading a record header costs memory for every key it holds. The map parseHeader builds in internal/core/history/store.go keeps every key of a header, so a header of very many distinct keys costs several times its own size.
