---
schema_version: 1
id: "iss-2701011957492456"
slug: "record-writers-replace-words-silently"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "check of delivered record features"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/decisions/record.go"
remedy: "report the count of replaced spans from every verb that writes through the redactor, in text and JSON"
---

A record writer can replace words before writing and say nothing: abcd decide, in both forms, throws away the count the redactor returns, and intent creation, the audit and consistency ingests, reflect and the memory store do likewise. The writer finds out that a record's content differs from what was typed only by reading the file. The fault is a change made without notice; it is no security matter.
