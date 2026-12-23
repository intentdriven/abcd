---
schema_version: 1
id: "iss-2612230003013461"
slug: "every-write-to-the-review-sheet-store"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/reviewsheet/store.go"
remedy: "In stale (reviewsheet/store.go), skip a sheet whose id carries a time within the keeping period before opening it, and pass the one listing on to pick. The pruning rule does not change. Time one write against a store of about 2,000 sheets before and after."
---

Every write to the review sheet store opens and lists every sheet in it to look for ones older than 180 days, although a sheet opened within that time cannot be that old. A lane writes up to about eight times, so the cost per lane grows until the store holds 180 days of sheets, which could be a few thousand. A lane's first write also reads every sheet a second time.
