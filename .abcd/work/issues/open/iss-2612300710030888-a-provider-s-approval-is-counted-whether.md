---
schema_version: 1
id: "iss-2612300710030888"
slug: "a-provider-s-approval-is-counted-whether"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "repairs to abcd land review codex after its first reading"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/landreview.go"
remedy: "Apply the Codex route's rule (dcn-2612300709597724) in the shared check: ask for a section headed `### Files read` before the verdict, and count a SHIP only where a line of it names a path the change touches, as the request shows it, with at least three words of its own beside it"
---

A provider's approval is counted whether or not it says anything of the change: abcd land review judges a connected provider's SHIP by the verdict line alone, so an answer that speaks of no file it was sent passes as a review
