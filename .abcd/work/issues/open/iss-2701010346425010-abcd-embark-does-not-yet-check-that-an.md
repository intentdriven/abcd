---
schema_version: 1
id: "iss-2701010346425010"
slug: "abcd-embark-does-not-yet-check-that-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the embark id rule"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/embark.go"
remedy: "Parse each incoming intent and spec with its store's own parser and size cap, in the plan and again under the locks, and report a failure as a conflict that names the file; the cap then bounds the frontmatter read too."
---

abcd embark does not yet check that an incoming intent or spec is one its store can load, with its required fields and within the store's size cap. A record the store cannot load is written, and the commands that read that store then stop until the file is removed. Embark also reads the frontmatter of a file up to 16 MiB, past the store's 256 KiB cap.
