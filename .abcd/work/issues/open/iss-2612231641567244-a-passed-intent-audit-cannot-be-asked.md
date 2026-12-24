---
schema_version: 1
id: "iss-2612231641567244"
slug: "a-passed-intent-audit-cannot-be-asked"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the fix for iss-2612231616037984"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/intent/audit.go"
remedy: "Give intent audit a way to ask a recorded audit again that writes a new request and keeps the earlier answer in the record."
---

A passed intent audit cannot be asked again: intent audit of that intent answers already_ingested and writes no request, so an audit a provider answered without the delivered code can get a second answer only through its old request file, which is not committed and may have been swept.
