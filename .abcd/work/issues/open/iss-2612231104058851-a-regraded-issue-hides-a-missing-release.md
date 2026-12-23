---
schema_version: 1
id: "iss-2612231104058851"
slug: "a-regraded-issue-hides-a-missing-release"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "review of a combined landing"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/capture/auditowed.go"
remedy: "Before linking an issue by its grade, confirm that the newest release tag the checkout holds is the newest release, or refuse and name git fetch --tags."
---

An issue regraded by hand hides that a clone lacks the newest release tag. missingTag in internal/core/capture/auditowed.go tells from an open issue's deferral that a tag is missing, but an issue regraded to major by hand carries no deferral, so nothing shows that the tag is missing and what holds the next release is judged against an older one.
