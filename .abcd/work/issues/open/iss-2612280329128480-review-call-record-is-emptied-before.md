---
schema_version: 1
id: "iss-2612280329128480"
slug: "review-call-record-is-emptied-before"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "review of v0.19.3"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/trace.go"
remedy: "Write the completed record to a temporary file beside it and rename it over, so the first record stands until the second is whole. Test first: a write that fails leaves the first record unchanged."
---

The record a land review writes before it calls a provider is emptied before it is completed: callTrace.close opens it with truncation and then writes, and ignores a failed write. The comment says the record written before the send still says the call was made if the rewrite fails, but a failed or interrupted write leaves it empty or partial, for a call that may still be billed.
