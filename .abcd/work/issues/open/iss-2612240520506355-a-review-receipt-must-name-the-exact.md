---
schema_version: 1
id: "iss-2612240520506355"
slug: "a-review-receipt-must-name-the-exact"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lint/lint.go"
remedy: "In `FloatingJudgeModel`, split the text at `+`, trim each part, and refuse an empty part or a floating one, naming it. The writer, the gate and the docs review then agree. Tests, seen to fail first: a joined name with one floating part, and one with an empty part, are refused; every joined name in the committed receipts still passes."
---

A review receipt must name the exact model that judged, so that the review can be run again. A name without a version, such as `claude-opus`, is refused. The field may also hold several models joined by `+`, and then one version is enough for all: `claude-opus+claude-sonnet-4-8` is accepted, although the first model has none. The check asks only whether a digit stands anywhere in the text; the word `latest` is refused in any part. The release gate and the record of the docs review use the same check. All 25 joined names in the committed receipts have a version in each part, so no stored receipt is wrong today. Found by reading the code; it was not run.
